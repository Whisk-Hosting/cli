package whisk

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/mediaplan"
	"github.com/whisk-run/contract/run"
)

// transcodeWindow bounds one ffmpeg or ffprobe run on this computer: a long video at 1080p on
// a slow one.
const transcodeWindow = 6 * time.Hour

// isMediaType is whether a file of this type is video or sound, which --transcode-locally makes copies of.
// Pure.
func isMediaType(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	return strings.HasPrefix(ct, "video/") || strings.HasPrefix(ct, "audio/")
}

// copyNames are the names of a file's copies in mediaplan.Files' order. Pure.
func copyNames(copies map[string]string) []string {
	var out []string
	for _, n := range mediaplan.Files() {
		if _, ok := copies[n]; ok {
			out = append(out, n)
		}
	}
	return out
}

// transcodeHere makes the copies Whisk would make of a video or sound file, on this computer,
// with the FFmpeg installed here and the same plan Whisk's servers run (contract/mediaplan), into
// a new folder under tmp. It answers each copy's path by name and the folder, for the caller to
// remove once the copies are sent.
func transcodeHere(ctx context.Context, f uploadFile, tmp string, log io.Writer) (map[string]string, string, error) {
	ffmpeg, ffprobe, err := ffmpegHere()
	if err != nil {
		return nil, "", err
	}
	dir, err := os.MkdirTemp(tmp, "whisk-transcode-")
	if err != nil {
		return nil, "", output.New("INVALID_REQUEST", "Cannot make a folder for the copies: "+err.Error()+".", "Free some space in the temporary folder, or leave out --transcode-locally.", nil)
	}
	fail := func(why, fix string) (map[string]string, string, error) {
		os.RemoveAll(dir)
		return nil, "", output.New("TRANSCODE_FAILED", "Cannot transcode "+f.name+" here: "+why+".", fix, map[string]any{"file": f.path})
	}
	probePath := filepath.Join(dir, "probe.json")
	if out, err := run.Command(ctx, transcodeWindow, ffprobe, mediaplan.ProbeArgs(f.path, probePath)...).CombinedOutput(); err != nil {
		return fail("ffprobe could not read it ("+ffmpegSaid(out, err)+")", "Check that it is a video or sound file, or leave out --transcode-locally for Whisk to try.")
	}
	raw, err := os.ReadFile(probePath)
	if err != nil {
		return fail(err.Error(), "Run the same command again.")
	}
	probe, err := mediaplan.ParseProbe(raw)
	if err != nil {
		return fail(err.Error(), "Check that it is a video or sound file.")
	}
	all := map[string]string{}
	for _, n := range mediaplan.Files() {
		all[n] = ""
	}
	plan, err := mediaplan.Plan(probe, all, min(runtime.NumCPU(), mediaplan.MaxThreads), f.path, dir)
	if err != nil {
		return fail("it has no video or sound FFmpeg can read", "Check that it is a video or sound file.")
	}
	copies := map[string]string{}
	for _, o := range plan.Outputs {
		fmt.Fprintf(log, "transcode: %s to %s\n", f.name, o.Name)
		if out, err := run.Command(ctx, transcodeWindow, ffmpeg, o.Args...).CombinedOutput(); err != nil {
			return fail("FFmpeg could not make "+o.Name+" ("+ffmpegSaid(out, err)+")",
				"Install an FFmpeg built with libx264 (https://ffmpeg.org/download.html), or leave out --transcode-locally for Whisk to transcode it.")
		}
		copies[o.Name] = filepath.Join(dir, o.Name)
	}
	return copies, dir, nil
}

// ffmpegHere finds ffmpeg and ffprobe on this computer's PATH.
func ffmpegHere() (string, string, error) {
	var found []string
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		p, err := exec.LookPath(name)
		if err != nil {
			return "", "", output.New("FFMPEG_MISSING", name+" is not installed on this computer, and --transcode-locally runs it here.",
				"Install FFmpeg (https://ffmpeg.org/download.html, or brew install ffmpeg, or apt install ffmpeg), or leave out --transcode-locally for Whisk to transcode on its servers.", nil)
		}
		found = append(found, p)
	}
	return found[0], found[1], nil
}

// ffmpegSaid is the last line FFmpeg wrote, or the error when it wrote nothing. Pure.
func ffmpegSaid(out []byte, err error) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return last
	}
	return err.Error()
}

// sendCopies posts each copy the authorisation has a form for, before the file itself, so the
// copies are there when Whisk checks them.
func sendCopies(s *session, client *api.Client, auth api.UploadAuthorisation, f uploadFile, log io.Writer) error {
	for _, name := range copyNames(f.copies) {
		form, ok := auth.Copies[name]
		if !ok {
			return output.New("PLATFORM_UNAVAILABLE", "The platform gave no form for the copy "+name+".",
				"Update the CLI with whisk update, then run the same whisk uploads add again.", map[string]any{"upload": auth.ID})
		}
		file, err := os.Open(f.copies[name])
		if err != nil {
			return output.New("INVALID_REQUEST", "Cannot read the copy "+name+": "+err.Error()+".", "Run the same whisk uploads add again.", nil)
		}
		info, err := file.Stat()
		if err == nil {
			fmt.Fprintf(log, "upload: %s's copy %s (%s)\n", f.name, name, sizeMB(info.Size()))
			err = client.PostUpload(s.ctx, api.UploadAuthorisation{URL: form.URL, Method: form.Method, Fields: form.Fields}, name, form.ContentType, file, info.Size(), nil)
		}
		file.Close()
		if err != nil {
			return output.New("PLATFORM_UNAVAILABLE", f.name+"'s copy "+name+" did not upload: "+err.Error()+".",
				"Run the same whisk uploads add --transcode-locally again.", map[string]any{"file": f.path, "upload": auth.ID})
		}
	}
	return nil
}
