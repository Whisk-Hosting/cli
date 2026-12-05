package whisk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
	"github.com/whisk-run/contract/run"
)

var (
	partsFrom int64 = 16 << 20
	partRetry       = []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
)

const partWorkers = 6

type partsState struct {
	ID       string    `json:"id"`
	UploadID string    `json:"upload_id"`
	Org      string    `json:"org"`
	App      string    `json:"app"`
	File     string    `json:"file"`
	Bytes    int64     `json:"bytes"`
	Modified time.Time `json:"modified"`
}

func partsStatePath(cfgDir, org, app, file string, size int64, modified time.Time) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s\x00%d\x00%d", org, app, file, size, modified.UnixNano()))
	return filepath.Join(cfgDir, "uploads", hex.EncodeToString(sum[:16])+".json")
}

func readPartsState(path string) (partsState, bool) {
	var st partsState
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &st) != nil || st.ID == "" || st.UploadID == "" {
		return partsState{}, false
	}
	return st, true
}

func writePartsState(path string, st partsState) {
	b, _ := json.Marshal(st)
	if os.MkdirAll(filepath.Dir(path), 0o700) == nil {
		_ = os.WriteFile(path, b, 0o600)
	}
}

func addInParts(s *session, client *api.Client, org, app string, f uploadFile, visibility string, log io.Writer) (api.Upload, error) {
	info, err := f.file.Stat()
	if err != nil {
		return api.Upload{}, output.New("INVALID_REQUEST", "Cannot read "+f.path+": "+err.Error()+".", "Pass the path of a file on this computer.", nil)
	}
	statePath := partsStatePath(s.cfgDir, org, app, f.path, f.size, info.ModTime())
	quiet := s.quiet || s.json
	say := func(format string, a ...any) {
		if !quiet {
			fmt.Fprintf(s.env.Stderr, "upload: "+format+"\n", a...)
		}
	}
	var id string
	var parts api.UploadParts
	if st, ok := readPartsState(statePath); ok {
		parts, err = client.UploadPartsOf(s.ctx, org, app, st.ID, st.UploadID)
		var ae *api.Error
		switch {
		case err == nil:
			id = st.ID
			if note := uploadScanNote(f, 0); note != "" {
				fmt.Fprintln(log, note)
			}
			say("carrying on %s: %d of %d parts already stored", f.name, storedParts(parts), parts.Count)
		case errors.As(err, &ae) && (ae.Code == "UPLOAD_NOT_RESUMABLE" || ae.Code == "NOT_FOUND"):
			_ = os.Remove(statePath)
			say("starting %s again: its earlier upload is no longer kept", f.name)
		default:
			return api.Upload{}, wrap(err)
		}
	}
	if id == "" {
		auth, err := client.AuthoriseUpload(s.ctx, org, app, f.name, f.contentType, visibility, f.size, true, copyNames(f.copies))
		if err != nil {
			return api.Upload{}, wrap(err)
		}
		if err := sendCopies(s, client, auth, f, log); err != nil {
			return api.Upload{}, err
		}
		if auth.Parts == nil {
			return api.Upload{}, output.New("PLATFORM_UNAVAILABLE", "The platform answered a form where parts were asked for.",
				"Update the CLI with whisk update, then run the same whisk uploads add again.", map[string]any{"upload": auth.ID})
		}
		if note := uploadScanNote(f, auth.ScanMaxBytes); note != "" {
			fmt.Fprintln(log, note)
		}
		id, parts = auth.ID, *auth.Parts
		writePartsState(statePath, partsState{ID: id, UploadID: parts.UploadID, Org: org, App: app, File: f.path, Bytes: f.size, Modified: info.ModTime()})
		say("%s (%s, %s) in %d parts", f.name, f.contentType, sizeMB(f.size), parts.Count)
	}
	if !parts.Complete {
		refresh := func(ctx context.Context) (api.UploadParts, error) {
			return client.UploadPartsOf(ctx, org, app, id, parts.UploadID)
		}
		if err := sendParts(s.ctx, client, f.file, parts, refresh, uploadProgress(s.env.Stderr, f.size, quiet)); err != nil {
			var ae *api.Error
			if errors.As(err, &ae) {
				return api.Upload{}, wrap(err)
			}
			return api.Upload{}, output.New("PLATFORM_UNAVAILABLE", f.name+" stopped part way: "+err.Error()+".",
				"Run the same whisk uploads add again; it carries on from the parts already stored.", map[string]any{"file": f.path, "upload": id})
		}
	}
	u, err := api.Send(s.ctx, client, endpoints.CompleteUpload, apitypes.UploadPartsRequest{UploadID: parts.UploadID}, org, app, id)
	if err != nil {
		return api.Upload{}, wrap(err)
	}
	_ = os.Remove(statePath)
	return u, nil
}

func storedParts(p api.UploadParts) int {
	n := 0
	for _, pt := range p.Parts {
		if pt.ETag != "" {
			n++
		}
	}
	return n
}

func sendParts(ctx context.Context, client *api.Client, file io.ReaderAt, parts api.UploadParts, refresh func(context.Context) (api.UploadParts, error), progress func(int64)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var mu sync.Mutex
	current := parts
	sent := int64(0)
	todo := []int{}
	for _, p := range parts.Parts {
		if p.ETag != "" {
			sent += p.Bytes
		} else {
			todo = append(todo, p.Number)
		}
	}
	if progress != nil && sent > 0 {
		progress(sent)
	}
	urlFor := func(number int, force bool) (api.UploadPart, error) {
		mu.Lock()
		defer mu.Unlock()
		if force || (!current.URLsExpireAt.IsZero() && time.Until(current.URLsExpireAt) < 5*time.Minute) {
			fresh, err := refresh(ctx)
			if err != nil {
				return api.UploadPart{}, err
			}
			current = fresh
		}
		for _, p := range current.Parts {
			if p.Number == number {
				return p, nil
			}
		}
		return api.UploadPart{}, fmt.Errorf("the platform did not name part %d", number)
	}
	send := func(number int) error {
		force := false
		for attempt := 0; ; attempt++ {
			p, err := urlFor(number, force)
			if err != nil {
				return err
			}
			if p.URL == "" {
				return nil
			}
			_, err = client.PutPart(ctx, p.URL, io.NewSectionReader(file, int64(number-1)*parts.PartSize, p.Bytes), p.Bytes)
			if err == nil {
				mu.Lock()
				sent += p.Bytes
				if progress != nil {
					progress(sent)
				}
				mu.Unlock()
				return nil
			}
			var pe *api.PartError
			status := 0
			if errors.As(err, &pe) {
				status = pe.Status
			}
			retryable := status == 0 || status == 403 || status == 408 || status == 429 || status >= 500
			if !retryable || attempt >= len(partRetry) || ctx.Err() != nil {
				return fmt.Errorf("part %d of %d: %w", number, parts.Count, err)
			}
			force = status == 403
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(partRetry[attempt]):
			}
		}
	}
	var first error
	var once sync.Once
	err := run.Each(ctx, partWorkers, todo, func(ctx context.Context, number int) error {
		if ctx.Err() != nil {
			return nil
		}
		err := send(number)
		if err != nil {
			once.Do(func() { first = err; cancel() })
		}
		return err
	})
	if first != nil {
		return first
	}
	return err
}
