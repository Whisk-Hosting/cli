package mediaplan

import (
	"strings"
	"testing"
)

func mp4(duration string, streams ...Stream) Probe {
	p := Probe{Streams: streams}
	p.Format.Duration, p.Format.FormatName = duration, "mov,mp4,m4a,3gp,3g2,mj2"
	return p
}

func h264(w, h int) Stream {
	return Stream{Index: 0, CodecType: "video", CodecName: "h264", Profile: "High", PixFmt: "yuv420p", Width: w, Height: h, SampleAspectRatio: "1:1", AvgFrameRate: "30/1"}
}

var aac = Stream{Index: 1, CodecType: "audio", CodecName: "aac", Channels: 2}

func jpeg(w, h int) Probe {
	p := Probe{Streams: []Stream{{CodecType: "video", CodecName: "mjpeg", Width: w, Height: h}}}
	p.Format.FormatName = "image2"
	return p
}

func TestCheck(t *testing.T) {
	with := func(s Stream, f func(*Stream)) Stream { f(&s); return s }
	for _, tc := range []struct {
		name, file string
		p          Probe
		why        string // a word of the answer, "" for none
	}{
		{"a 720p copy", File720, mp4("10", h264(1280, 720), aac), ""},
		{"a portrait 1080p copy", File1080, mp4("10", h264(1080, 1920), aac), ""},
		{"a silent copy", File720, mp4("10", h264(1280, 720)), ""},
		{"a 480p copy", File480, mp4("10", h264(854, 480), aac), ""},
		{"a small video's 480 copy at its own size", File480, mp4("10", h264(640, 360), aac), ""},
		{"a 720p file named 1080", File1080, mp4("10", h264(1280, 720), aac), "short side 1080"},
		{"a 480 copy past 480", File480, mp4("10", h264(1280, 720), aac), "short side 480"},
		{"HEVC", File720, mp4("10", with(h264(1280, 720), func(s *Stream) { s.CodecName = "hevc" }), aac), "H.264"},
		{"10-bit", File720, mp4("10", with(h264(1280, 720), func(s *Stream) { s.PixFmt = "yuv420p10le" }), aac), "yuv420p"},
		{"turned", File720, mp4("10", with(h264(1280, 720), func(s *Stream) { s.Tags = map[string]string{"rotate": "90"} }), aac), "unturned"},
		{"over 30 fps at 480", File480, mp4("10", with(h264(854, 480), func(s *Stream) { s.AvgFrameRate = "60/1" }), aac), "30 fps"},
		{"not MP4", File720, func() Probe { p := mp4("10", h264(1280, 720)); p.Format.FormatName = "matroska,webm"; return p }(), "not MP4"},
		{"Opus sound", File720, mp4("10", h264(1280, 720), Stream{Index: 1, CodecType: "audio", CodecName: "opus", Channels: 2}), "AAC"},
		{"5.1 sound", File720, mp4("10", h264(1280, 720), Stream{Index: 1, CodecType: "audio", CodecName: "aac", Channels: 6}), "AAC"},
		{"no picture", File720, mp4("10", aac), "no picture"},
		{"a name Whisk does not keep", "4k.mp4", mp4("10", h264(3840, 2160)), "not a copy"},
		{"a poster", FilePoster, jpeg(1280, 720), ""},
		{"a poster too large", FilePoster, jpeg(3840, 2160), "at most 720"},
		{"a PNG poster", FilePoster, func() Probe { p := jpeg(1280, 720); p.Streams[0].CodecName = "png"; return p }(), "not a JPEG"},
		{"an m4a", FileAudio, mp4("10", aac), ""},
		{"an m4a with a picture", FileAudio, mp4("10", h264(1280, 720), aac), "one sound track"},
		{"an MP3 named m4a", FileAudio, func() Probe {
			p := mp4("10", Stream{CodecType: "audio", CodecName: "mp3", Channels: 2})
			p.Format.FormatName = "mp3"
			return p
		}(), "not MP4"},
	} {
		err := Check(tc.file, tc.p)
		switch {
		case tc.why == "" && err != nil:
			t.Errorf("%s: %v", tc.name, err)
		case tc.why != "" && (err == nil || !strings.Contains(err.Error(), tc.why)):
			t.Errorf("%s: got %v, want one saying %q", tc.name, err, tc.why)
		}
	}
}

func TestProvided(t *testing.T) {
	full := map[string]Probe{File720: mp4("60.0", h264(1280, 720), aac), File480: mp4("60.4", h264(854, 480), aac), FilePoster: jpeg(1280, 720)}
	got, err := Provided(full)
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != KindVideo || got.DurationMS != 60000 || got.Width != 1280 || got.Height != 720 || len(got.Outputs) != 3 ||
		got.Outputs[0].Name != File720 || got.Outputs[2].Name != FilePoster || got.Outputs[2].ContentType != "image/jpeg" {
		t.Errorf("provided = %+v", got)
	}
	audio, err := Provided(map[string]Probe{FileAudio: mp4("90.5", aac)})
	if err != nil || audio.Kind != KindAudio || audio.DurationMS != 90500 {
		t.Errorf("audio = %+v, %v", audio, err)
	}
	for _, tc := range []struct {
		name   string
		copies map[string]Probe
		why    string
	}{
		{"no poster", map[string]Probe{File720: full[File720]}, "poster.jpg"},
		{"only a poster", map[string]Probe{FilePoster: full[FilePoster]}, "poster.jpg"},
		{"audio beside video", map[string]Probe{File720: full[File720], FilePoster: full[FilePoster], FileAudio: mp4("60", aac)}, "goes alone"},
		{"lengths differ", map[string]Probe{File720: full[File720], File480: mp4("75", h264(854, 480)), FilePoster: full[FilePoster]}, "same length"},
		{"one copy fails", map[string]Probe{File720: mp4("60", h264(1280, 720), Stream{Index: 1, CodecType: "audio", CodecName: "opus", Channels: 2}), FilePoster: full[FilePoster]}, "AAC"},
		{"an unknown name", map[string]Probe{"360.mp4": full[File480], File720: full[File720], FilePoster: full[FilePoster]}, "not a copy"},
		{"nothing", map[string]Probe{}, "poster.jpg"},
	} {
		if _, err := Provided(tc.copies); err == nil || !strings.Contains(err.Error(), tc.why) {
			t.Errorf("%s: got %v, want one saying %q", tc.name, err, tc.why)
		}
	}
}

func TestPlanWritesWhereItIsTold(t *testing.T) {
	plan, err := Plan(mp4("10", h264(1920, 1080), aac), map[string]string{File1080: "", File720: "", File480: "", FilePoster: ""}, 4, "/tmp/x/in.mov", "/tmp/x/out")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range plan.Outputs {
		args := strings.Join(o.Args, " ")
		if !strings.Contains(args, "-i /tmp/x/in.mov") || !strings.HasSuffix(args, "/tmp/x/out/"+o.Name) || !strings.Contains(args, "-threads 4") {
			t.Errorf("%s: %s", o.Name, args)
		}
	}
	if strings.Join(ProbeArgs("/a/in", "/a/probe.json"), " ") != "-hide_banner -loglevel error -print_format json -show_format -show_streams -o /a/probe.json /a/in" {
		t.Errorf("probe args = %v", ProbeArgs("/a/in", "/a/probe.json"))
	}
}
