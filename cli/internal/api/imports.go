package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"sort"
	"strings"
	"time"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
	"github.com/whisk-run/contract/run/runhttp"
)

type ImportAuthorisation = apitypes.DatabaseImportAuthorisation

func (c *Client) AuthoriseImport(ctx context.Context, org, app string, size int64) (ImportAuthorisation, error) {
	return Send(ctx, c, endpoints.AuthoriseImport, apitypes.AuthoriseImportRequest{Bytes: size}, org, app)
}

func (c *Client) ImportDatabase(ctx context.Context, org, app, id string, swap bool) (Restore, error) {
	return Send(ctx, c, endpoints.StartRestore, apitypes.StartRestoreRequest{Import: id, Swap: swap}, org, app)
}

const uploadWindow = 6 * time.Hour

func (c *Client) UploadDump(ctx context.Context, auth ImportAuthorisation, r io.Reader, size int64, progress func(sent int64)) error {
	return c.postForm(ctx, auth.URL, auth.Fields, "dump.pgc", "application/octet-stream", r, size, progress)
}

func (c *Client) postForm(ctx context.Context, url string, fields map[string]string, filename, contentType string, r io.Reader, size int64, progress func(sent int64)) error {
	head, tail, formType, err := formParts(fields, filename, contentType)
	if err != nil {
		return err
	}
	body := io.MultiReader(bytes.NewReader(head), &counting{r: io.LimitReader(r, size), report: progress}, bytes.NewReader(tail))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(head)) + size + int64(len(tail))
	req.Header.Set("Content-Type", formType)
	req.Header.Set("User-Agent", c.UserAgent)
	hc := runhttp.Client(uploadWindow)
	hc.CheckRedirect = SafeRedirect
	res, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("uploading: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("the store refused it: %s %s", res.Status, strings.TrimSpace(string(msg)))
	}
	return nil
}

func formParts(fields map[string]string, filename, fileType string) (head, tail []byte, contentType string, err error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	names := make([]string, 0, len(fields))
	for k := range fields {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if err := w.WriteField(k, fields[k]); err != nil {
			return nil, nil, "", err
		}
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+quoteEscaper.Replace(filename)+`"`)
	h.Set("Content-Type", fileType)
	if _, err := w.CreatePart(h); err != nil {
		return nil, nil, "", err
	}
	head = append([]byte(nil), buf.Bytes()...)
	buf.Reset()
	if err := w.Close(); err != nil {
		return nil, nil, "", err
	}
	tail = append([]byte(nil), buf.Bytes()...)
	return head, tail, w.FormDataContentType(), nil
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

type counting struct {
	r      io.Reader
	n      int64
	report func(int64)
}

func (c *counting) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if c.report != nil && n > 0 {
		c.report(c.n)
	}
	return n, err
}
