// Package mediaplan decides how a video or audio file is transcoded into the copies every browser
// plays: which copies, with which ffmpeg arguments, and whether a copy made elsewhere is one Whisk
// would have made (Check). Whisk's nodes run it on uploads, and whisk uploads add --transcode-locally runs
// it on the developer's computer, so a copy made either way is the same. All of it is pure.
package mediaplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Copy names: each copy is stored under them beside the upload.
const (
	File1080   = "1080.mp4"
	File720    = "720.mp4"
	File480    = "480.mp4"
	FilePoster = "poster.jpg"
	FileAudio  = "audio.m4a"
)

// Kinds of transcoded media.
const (
	KindVideo = "video"
	KindAudio = "audio"
)

// MinThreads and MaxThreads bound a transcode's threads (Threads): two on the busiest machine,
// and about where x264 stops getting faster for these sizes.
const (
	MinThreads = 2
	MaxThreads = 12
)

// Probe is the part of ffprobe's JSON (-show_format -show_streams) a plan reads.
type Probe struct {
	Streams []Stream `json:"streams"`
	Format  struct {
		Duration   string `json:"duration"`
		FormatName string `json:"format_name"`
	} `json:"format"`
}

// Stream is one stream of the probe.
type Stream struct {
	Index             int               `json:"index"`
	CodecType         string            `json:"codec_type"`
	CodecName         string            `json:"codec_name"`
	Profile           string            `json:"profile"`
	PixFmt            string            `json:"pix_fmt"`
	Channels          int               `json:"channels"`
	Width             int               `json:"width"`
	Height            int               `json:"height"`
	SampleAspectRatio string            `json:"sample_aspect_ratio"`
	AvgFrameRate      string            `json:"avg_frame_rate"`
	RFrameRate        string            `json:"r_frame_rate"`
	Duration          string            `json:"duration"`
	Tags              map[string]string `json:"tags"`
	SideData          []struct {
		Rotation float64 `json:"rotation"`
	} `json:"side_data_list"`
	Disposition struct {
		AttachedPic int `json:"attached_pic"`
		StillImage  int `json:"still_image"`
	} `json:"disposition"`
}

// ParseProbe reads ffprobe's JSON.
func ParseProbe(raw []byte) (Probe, error) {
	var p Probe
	if err := json.Unmarshal(raw, &p); err != nil {
		return Probe{}, fmt.Errorf("mediaplan: probe: %w", err)
	}
	return p, nil
}

// Output is one file a conversion makes: its name, the type it is stored with, and the
// ffmpeg arguments that write it to MediaWork/name.
type Output struct {
	Name        string
	ContentType string
	Args        []string
}

// Planned is what a conversion makes of one original.
type Planned struct {
	Kind          string // video or audio
	Width, Height int    // as displayed; zero for audio
	DurationMS    int64
	Outputs       []Output
}

// ErrNoMedia is the plan for an original with neither a video nor an audio stream the
// converter can read.
var ErrNoMedia = errors.New("mediaplan: no video or audio stream")

// ProbeArgs are ffprobe's arguments: the format and streams of in, as JSON, into out.
func ProbeArgs(in, out string) []string {
	return []string{"-hide_banner", "-loglevel", "error", "-print_format", "json", "-show_format", "-show_streams", "-o", out, in}
}

// MediaThreads is how many threads a conversion runs with on a node of cores CPUs that is busy
// percent busy (100 is every CPU): the idle cores, between MinThreads and MaxThreads
// and never more than the node has. The conversion runs at the lowest CPU weight besides, so
// work that starts after it still comes first. Pure.
func Threads(cores int, busy float64) int {
	if cores <= 0 {
		return MinThreads
	}
	idle := int(math.Floor(float64(cores) * (1 - min(max(busy, 0), 100)/100)))
	return max(MinThreads, min(idle, MaxThreads, cores))
}

// MediaPlan decides the outputs of a conversion from the probe (NODE-AGENT.md §A11b), each run
// with threads threads (MediaThreads). Only the outputs allowed names are planned; allowed is
// the request's put_urls.
func Plan(p Probe, allowed map[string]string, threads int, in, dir string) (Planned, error) {
	n := strconv.Itoa(max(1, threads))
	video, hasVideo := firstStream(p, isPicture)
	audio, hasAudio := firstStream(p, func(s Stream) bool { return s.CodecType == "audio" })
	duration := durationMS(p, video, audio, hasVideo)
	if !hasVideo && !hasAudio {
		return Planned{}, ErrNoMedia
	}
	keep := func(o Output) bool { _, ok := allowed[o.Name]; return ok }

	if !hasVideo {
		return Planned{Kind: KindAudio, DurationMS: duration, Outputs: filter([]Output{{
			Name:        FileAudio,
			ContentType: "audio/mp4",
			Args:        concat(inputArgs(n, in), []string{"-map", streamRef(audio), "-map_metadata", "-1"}, audioArgs(audio), []string{"-movflags", "+faststart", dir + "/" + FileAudio}),
		}}, keep)}, nil
	}

	width, height := displayed(video)
	short := min(width, height)
	fps := frameRate(video)
	outputs := []Output{}
	for _, v := range []struct {
		name    string
		short   int
		profile string
	}{{File1080, 1080, "high"}, {File720, 720, "high"}, {File480, 480, "main"}} {
		target := v.short
		if v.name == File480 {
			target = min(target, even(short))
		} else if short < v.short {
			continue
		}
		w, h := scaled(width, height, target)
		maps := []string{"-map", streamRef(video)}
		sound := []string{"-an"}
		if hasAudio {
			maps = append(maps, "-map", streamRef(audio))
			sound = audioArgs(audio)
		}
		picture := []string{"-vf", videoFilter(fps, target, w, h),
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-profile:v", v.profile, "-pix_fmt", "yuv420p", "-threads", n}
		if PlaysAsIs(video, fps, target) {
			picture = []string{"-c:v", "copy"}
		}
		outputs = append(outputs, Output{
			Name:        v.name,
			ContentType: "video/mp4",
			Args: concat(inputArgs(n, in), maps, []string{"-map_metadata", "-1"}, picture,
				sound, []string{"-movflags", "+faststart", dir + "/" + v.name}),
		})
	}

	seek := []string{}
	if duration > 1000 {
		seek = []string{"-ss", "1"}
	}
	pw, ph := scaled(width, height, min(720, even(short)))
	outputs = append(outputs, Output{
		Name:        FilePoster,
		ContentType: "image/jpeg",
		Args: concat([]string{"-hide_banner", "-nostdin", "-loglevel", "error", "-threads", n}, seek, []string{"-i", in,
			"-map", streamRef(video), "-map_metadata", "-1", "-vf", fmt.Sprintf("scale=%d:%d,setsar=1", pw, ph),
			"-frames:v", "1", "-q:v", "3", "-update", "1", dir + "/" + FilePoster}),
	})
	return Planned{Kind: KindVideo, Width: width, Height: height, DurationMS: duration, Outputs: filter(outputs, keep)}, nil
}

func inputArgs(threads, in string) []string {
	return []string{"-hide_banner", "-nostdin", "-loglevel", "error", "-threads", threads, "-filter_threads", threads, "-i", in}
}

// audioArgs encodes the sound as stereo AAC, or copies it when it already is AAC in one or two
// channels, which every browser plays.
func audioArgs(s Stream) []string {
	if s.CodecName == "aac" && s.Channels > 0 && s.Channels <= 2 {
		return []string{"-c:a", "copy"}
	}
	return []string{"-c:a", "aac", "-b:a", "128k", "-ac", "2"}
}

// PlaysAsIs is whether a copy with its short side at target can be the original's picture
// unchanged: H.264 in yuv420p at a profile every browser plays, already that size with square
// pixels, unturned, and within the copy's frame rate. Such a copy is remuxed, not encoded. Pure.
func PlaysAsIs(s Stream, fps float64, target int) bool {
	profiles := map[string]bool{"High": true, "Main": true, "Constrained Baseline": true, "Baseline": true}
	if s.CodecName != "h264" || s.PixFmt != "yuv420p" || !profiles[s.Profile] || turned(s) {
		return false
	}
	if num, den, ok := ratio(s.SampleAspectRatio); ok && num > 0 && den > 0 && num != den {
		return false
	}
	return min(s.Width, s.Height) == target && fps > 0 && fps <= float64(limitFor(target))
}

// videoFilter caps the frame rate (30, or 60 for a copy with a short side of 720 or more) and
// scales to the copy's size. ffmpeg has already applied the rotation when the filter runs.
func videoFilter(fps float64, short, w, h int) string {
	limit := limitFor(short)
	scale := fmt.Sprintf("scale=%d:%d,setsar=1", w, h)
	if fps > float64(limit) {
		return fmt.Sprintf("fps=%d,%s", limit, scale)
	}
	return scale
}

// isPicture is a moving picture: a video stream with a size that is not cover art or a still.
func isPicture(s Stream) bool {
	return s.CodecType == "video" && s.Width > 0 && s.Height > 0 && s.Disposition.AttachedPic == 0 && s.Disposition.StillImage == 0
}

func firstStream(p Probe, ok func(Stream) bool) (Stream, bool) {
	for _, s := range p.Streams {
		if ok(s) {
			return s, true
		}
	}
	return Stream{}, false
}

func streamRef(s Stream) string { return "0:" + strconv.Itoa(s.Index) }

// displayed is the size the picture is shown at: the sample aspect ratio applied, and width and
// height swapped for a quarter turn.
func displayed(s Stream) (int, int) {
	w, h := s.Width, s.Height
	if num, den, ok := ratio(s.SampleAspectRatio); ok && num > 0 && den > 0 && num != den {
		w = int(math.Round(float64(w) * float64(num) / float64(den)))
	}
	if quarterTurn(s) {
		return h, w
	}
	return w, h
}

func quarterTurn(s Stream) bool {
	turns := int(math.Round(rotation(s)/90)) % 2
	return turns != 0
}

// turned is whether the picture is shown turned at all.
func turned(s Stream) bool { return int(math.Round(rotation(s)/90))%4 != 0 }

func rotation(s Stream) float64 {
	rotation := 0.0
	for _, d := range s.SideData {
		if d.Rotation != 0 {
			rotation = d.Rotation
			break
		}
	}
	if rotation == 0 {
		rotation, _ = strconv.ParseFloat(s.Tags["rotate"], 64)
	}
	return rotation
}

// scaled is the size with the short side at target, the long side in proportion; both even,
// as H.264 in yuv420p needs.
func scaled(width, height, target int) (int, int) {
	short, long := min(width, height), max(width, height)
	l := max(2, 2*int(math.Round(float64(long)*float64(target)/float64(short)/2)))
	if width <= height {
		return target, l
	}
	return l, target
}

func even(n int) int { return max(2, n-n%2) }

func frameRate(s Stream) float64 {
	for _, r := range []string{s.AvgFrameRate, s.RFrameRate} {
		if num, den, ok := ratio(r); ok && num > 0 && den > 0 {
			return float64(num) / float64(den)
		}
	}
	return 0
}

func ratio(v string) (int64, int64, bool) {
	a, b, ok := strings.Cut(v, "/")
	if !ok {
		a, b, ok = strings.Cut(v, ":")
	}
	if !ok {
		return 0, 0, false
	}
	num, err1 := strconv.ParseInt(a, 10, 64)
	den, err2 := strconv.ParseInt(b, 10, 64)
	return num, den, err1 == nil && err2 == nil
}

func durationMS(p Probe, video, audio Stream, hasVideo bool) int64 {
	candidates := []string{p.Format.Duration, audio.Duration}
	if hasVideo {
		candidates = []string{p.Format.Duration, video.Duration, audio.Duration}
	}
	for _, d := range candidates {
		// The bound keeps a duration too long for int64 milliseconds (a file can claim any)
		// from wrapping to a negative number.
		if f, err := strconv.ParseFloat(d, 64); err == nil && f > 0 && f*1000 < math.MaxInt64 {
			return int64(math.Round(f * 1000))
		}
	}
	return 0
}

func filter(outputs []Output, keep func(Output) bool) []Output {
	out := []Output{}
	for _, o := range outputs {
		if keep(o) {
			out = append(out, o)
		}
	}
	return out
}

func concat(parts ...[]string) []string {
	out := []string{}
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Check is why a copy made elsewhere, named name, is not one Whisk would have made, or nil when
// it is: a video copy is MP4 holding H.264 in yuv420p at a profile every browser plays, square
// pixels, unturned, its short side the copy's size (480.mp4 at most 480) and its frame rate
// within the copy's, with stereo or mono AAC or no sound; audio.m4a is MP4 holding only stereo
// or mono AAC; poster.jpg is one JPEG picture with a short side of at most 720. Pure.
func Check(name string, p Probe) error {
	video, hasVideo := firstStream(p, isPicture)
	audio, hasAudio := firstStream(p, func(s Stream) bool { return s.CodecType == "audio" })
	mp4 := strings.Contains(p.Format.FormatName, "mp4")
	switch name {
	case FilePoster:
		pic, ok := firstStream(p, func(s Stream) bool { return s.CodecType == "video" && s.Width > 0 && s.Height > 0 })
		switch {
		case !ok || pic.CodecName != "mjpeg":
			return fmt.Errorf("%s is not a JPEG picture", name)
		case min(pic.Width, pic.Height) > 720:
			return fmt.Errorf("%s is %dx%d; its short side is at most 720", name, pic.Width, pic.Height)
		}
		return nil
	case FileAudio:
		switch {
		case !mp4:
			return fmt.Errorf("%s is not MP4 (M4A)", name)
		case hasVideo || !hasAudio:
			return fmt.Errorf("%s holds something other than one sound track", name)
		}
		return soundPlays(name, audio)
	}
	short, ok := map[string]int{File1080: 1080, File720: 720, File480: 480}[name]
	switch {
	case !ok:
		return fmt.Errorf("%s is not a copy Whisk keeps; the copies are %s", name, strings.Join(Files(), ", "))
	case !mp4:
		return fmt.Errorf("%s is not MP4", name)
	case !hasVideo:
		return fmt.Errorf("%s has no picture", name)
	}
	fps := frameRate(video)
	width, height := displayed(video)
	got := min(width, height)
	if name == File480 && got < 480 && got%2 == 0 && got > 0 {
		short = got
	}
	if !PlaysAsIs(video, fps, short) {
		return fmt.Errorf("%s is %s %s %s %dx%d at %.4g fps; it must be H.264 (Baseline, Main or High) in yuv420p, with square pixels, unturned, its short side %d and at most %d fps",
			name, video.CodecName, video.Profile, video.PixFmt, video.Width, video.Height, fps, short, limitFor(short))
	}
	if hasAudio {
		return soundPlays(name, audio)
	}
	return nil
}

// Files are the names of the copies, in the order a player prefers them.
func Files() []string { return []string{File1080, File720, File480, FilePoster, FileAudio} }

func soundPlays(name string, s Stream) error {
	if s.CodecName != "aac" || s.Channels < 1 || s.Channels > 2 {
		return fmt.Errorf("%s has %s sound in %d channels; it must be AAC in one or two", name, s.CodecName, s.Channels)
	}
	return nil
}

func limitFor(short int) int {
	if short >= 720 {
		return 60
	}
	return 30
}

// Provided is what a set of copies made elsewhere stands for, once every copy passes Check: video
// with a poster and at least one MP4, or audio alone, the copies agreeing on the length within a
// second. The answer is the plan as Whisk would have recorded it, its outputs the copies' names in
// Files' order. Pure.
func Provided(copies map[string]Probe) (Planned, error) {
	names := []string{}
	for _, n := range Files() {
		if _, ok := copies[n]; ok {
			names = append(names, n)
		}
	}
	if len(names) != len(copies) {
		for n := range copies {
			if !slices.Contains(names, n) {
				return Planned{}, fmt.Errorf("%s is not a copy Whisk keeps; the copies are %s", n, strings.Join(Files(), ", "))
			}
		}
	}
	for _, n := range names {
		if err := Check(n, copies[n]); err != nil {
			return Planned{}, err
		}
	}
	_, audioOnly := copies[FileAudio]
	videos := []string{}
	for _, n := range names {
		if n == File1080 || n == File720 || n == File480 {
			videos = append(videos, n)
		}
	}
	_, poster := copies[FilePoster]
	switch {
	case audioOnly && len(names) == 1:
		p := copies[FileAudio]
		audio, _ := firstStream(p, func(s Stream) bool { return s.CodecType == "audio" })
		d := durationMS(p, Stream{}, audio, false)
		return Planned{Kind: KindAudio, DurationMS: d, Outputs: outputs(names)}, nil
	case audioOnly:
		return Planned{}, errors.New("audio.m4a is the copy of a sound file and goes alone; a video's copies are its MP4s and its poster")
	case len(videos) == 0 || !poster:
		return Planned{}, errors.New("a video's copies are at least one of 1080.mp4, 720.mp4 and 480.mp4, and poster.jpg")
	}
	var first int64
	planned := Planned{Kind: KindVideo, Outputs: outputs(names)}
	for i, n := range videos {
		p := copies[n]
		video, _ := firstStream(p, isPicture)
		audio, _ := firstStream(p, func(s Stream) bool { return s.CodecType == "audio" })
		d := durationMS(p, video, audio, true)
		if i == 0 {
			first = d
			planned.DurationMS = d
			planned.Width, planned.Height = displayed(video)
			continue
		}
		if math.Abs(float64(d-first)) > 1000 {
			return Planned{}, fmt.Errorf("%s runs %.1f s and %s %.1f s; the copies of one video run the same length", videos[0], float64(first)/1000, n, float64(d)/1000)
		}
	}
	return planned, nil
}

func outputs(names []string) []Output {
	out := make([]Output, 0, len(names))
	for _, n := range names {
		ct := "video/mp4"
		switch n {
		case FilePoster:
			ct = "image/jpeg"
		case FileAudio:
			ct = "audio/mp4"
		}
		out = append(out, Output{Name: n, ContentType: ct})
	}
	return out
}
