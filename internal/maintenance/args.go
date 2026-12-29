package maintenance

import (
	"strconv"
	"strings"
)

// Op is one maintenance operation. Each names the ffmpeg video filter it applies and the
// verifier rules it relaxes (none for a flip: rule 6 holds in full).
type Op string

// OpHFlip mirrors the picture left to right (F77 v1).
const OpHFlip Op = "hflip"

var opFilters = map[Op]string{OpHFlip: "hflip"}

// Filter returns op's ffmpeg filter, or "" for an unknown op.
func (o Op) Filter() string { return opFilters[o] }

// Container families maintenance supports. The scanner admits only .mp4 and .mkv
// (scanner.mediaExts), so these are the whole surface.
const (
	FamilyMP4 = "mp4"
	FamilyMKV = "mkv"
)

// inputArgs opens src as the file it claims to be: no protocol but `file`, the demuxer
// forced, stdin closed. A playlist named .mkv can't make ffmpeg fetch anything.
func inputArgs(demuxer, src string) []string {
	return []string{"-nostdin", "-y", "-loglevel", "error",
		"-protocol_whitelist", "file", "-f", demuxer, "-i", toolArg(src)}
}

// sourceClock makes the encoder stamp frames on spec's own clock. By default ffmpeg uses the frame
// rate as the clock and rounds every frame to it, which moves a video that starts between two of its
// ticks, and the frames of a variable-rate one.
func sourceClock(spec string) []string { return []string{"-enc_time_base:" + spec, "demux"} }

// MP4Args builds the single ffmpeg pass for an MP4/MOV: every stream copied, the main video
// stream re-encoded and filtered, container and chapter metadata mapped. format is "mp4" or
// "mov", matching the source extension. exiftool restores the remaining tags afterwards.
// The encoder args are built here, for the same stream spec the filter targets, so the two
// can never disagree (cover art is a video stream too).
func MP4Args(p Probe, op Op, available map[string]bool, format, src, dst string) ([]string, error) {
	v, ok := p.MainVideo()
	if !ok {
		return nil, refuse(ReasonNoVideo, "")
	}
	spec := "v:" + strconv.Itoa(p.VideoOrdinal(v))
	enc, err := EncoderArgs(v, spec, available)
	if err != nil {
		return nil, err
	}
	// -copyts keeps the file's own times; ffmpeg would otherwise move a file that starts late to zero.
	args := append(inputArgs("mov", src), "-copyts")
	var names []string
	out := 0
	for _, s := range p.Streams {
		// The QuickTime chapter track is regenerated, in place, by -map_chapters; mapping the
		// source's copy too writes it twice (seen with two or more chapters).
		if len(p.Chapters) > 0 && isQTChapterTrack(s) {
			continue
		}
		// A track's udta `name` atom reads back as a `name` tag, but the muxer writes that atom
		// only from `title`, so -map_metadata alone drops it (HandBrake names audio tracks).
		if n, ok := s.Tags["name"]; ok && s.Tags["title"] == "" {
			names = append(names, "-metadata:s:"+strconv.Itoa(out), "title="+n)
		}
		args = append(args, "-map", "0:"+strconv.Itoa(s.Index))
		out++
	}
	args = append(args, "-c", "copy")
	args = append(args, names...)
	args = append(args, enc...)
	args = append(args, sourceClock(spec)...)
	args = append(args, "-filter:"+spec, op.Filter())
	// ffmpeg stamps its own encoder name ("Lavc libx264") into the sample description's
	// CompressorName unless one is set. The original's is kept; with none there is no way to
	// keep it empty (an empty value counts as unset), so Verify exempts that field.
	if e := v.Tags["encoder"]; e != "" {
		args = append(args, "-metadata:s:"+spec, "encoder="+e)
	}
	return append(args, "-map_metadata", "0", "-map_chapters", "0", "-fflags", "+bitexact",
		"-movflags", "+faststart", "-f", format, toolArg(dst)), nil
}

// MKVEncodeArgs builds step 1 for a Matroska file: only the main video track, re-encoded and
// filtered, into an intermediate carrying no tags or chapters of its own. -copyts keeps the file's
// own times: ffmpeg would otherwise shift the input to start at zero, and mkvmerge then sets the moved
// video beside audio that didn't move. AAC priming alone (a start of -0.023 s) made it a frame late.
func MKVEncodeArgs(p Probe, op Op, available map[string]bool, src, intermediate string) ([]string, error) {
	v, ok := p.MainVideo()
	if !ok {
		return nil, refuse(ReasonNoVideo, "")
	}
	enc, err := EncoderArgs(v, "v:0", available)
	if err != nil {
		return nil, err
	}
	args := inputArgs("matroska", src)
	args = append(args, "-copyts", "-map", "0:"+strconv.Itoa(v.Index))
	args = append(args, enc...)
	args = append(args, sourceClock("v:0")...)
	return append(args, "-filter:v:0", op.Filter(), "-map_metadata", "-1", "-map_chapters", "-1",
		"-fflags", "+bitexact", "-f", "matroska", toolArg(intermediate)), nil
}

// MKVMergeArgs builds step 2: dst is the original with its main video track removed plus the
// intermediate's track, put back in the original's position with the original's name,
// language and flags. Everything else (tracks, attachments, chapters, global and track tags)
// comes from the original byte for byte; mkvmerge regenerates the statistics tags. The
// original video track's own tags vanish with the removed track, so trackTags (from
// PrepareTrackTags; "" when there are none) carries them onto the new one. p must have a
// main video stream (MKVEncodeArgs refuses one without, and runs first).
func MKVMergeArgs(p Probe, src, intermediate, trackTags, dst string) []string {
	v, _ := p.MainVideo()
	vid := mkvTrackID(p, v)
	var order []string
	for _, s := range p.Streams {
		if s.CodecType == "attachment" {
			continue
		}
		if tid := mkvTrackID(p, s); tid == vid {
			order = append(order, "1:0")
		} else {
			order = append(order, "0:"+strconv.Itoa(tid))
		}
	}
	// --no-date: mkvmerge would stamp its own mux date (Segment Info DateUTC, ffprobe's
	// creation_time); Rebuild puts the original's back with mkvpropedit when it had one.
	args := append([]string{"-o", toolArg(dst), "--no-date"}, fontTypeArgs(p)...)
	if !hasTrackStatistics(p) {
		// A file mkvmerge never wrote carries no statistics tags; adding them would put new
		// tags on tracks that were only copied. One it did write gets them regenerated.
		args = append(args, "--disable-track-statistics-tags")
	}
	args = append(args, "-d", "!"+strconv.Itoa(vid), toolArg(src),
		"--no-global-tags", "--no-track-tags", "--no-chapters", "--no-attachments")
	args = append(args, newTrackArgs(0, v, trackTags)...)
	return append(args, toolArg(intermediate), "--track-order", strings.Join(order, ","))
}

// newTrackArgs gives track id of the intermediate the original s's name, language, flags and tags.
func newTrackArgs(id int, s Stream, trackTags string) []string {
	tid := strconv.Itoa(id) + ":"
	var args []string
	if name := s.Tags["title"]; name != "" {
		args = append(args, "--track-name", tid+name)
	}
	if lang := s.Tags["language"]; lang != "" {
		args = append(args, "--language", tid+lang)
	}
	args = append(args,
		"--default-track-flag", tid+flag(s.Disposition["default"]),
		"--forced-display-flag", tid+flag(s.Disposition["forced"]))
	if trackTags != "" {
		args = append(args, "--tags", tid+toolArg(trackTags))
	}
	return args
}

// fontTypeArgs keeps the original's font attachment types. By default mkvmerge rewrites old-style
// ones (application/x-font-ttf; from v103 application/x-truetype-font too) even on attachments it
// only copies, and Verify then refuses the file. The flag keeps those but turns font/* into them, so
// it is passed only when no attachment has a font/* type. It touches no other kind of attachment.
func fontTypeArgs(p Probe) []string {
	var args []string
	for _, s := range p.Streams {
		if s.CodecType != "attachment" || s.Tags["mimetype"] == "" {
			continue
		}
		if strings.HasPrefix(s.Tags["mimetype"], "font/") {
			return nil
		}
		args = []string{"--enable-legacy-font-mime-types"}
	}
	return args
}

// hasTrackStatistics reports whether any track carries mkvmerge's statistics tags.
func hasTrackStatistics(p Probe) bool {
	for _, s := range p.Streams {
		for k := range s.Tags {
			if hasTagBase(k, []string{"_STATISTICS_TAGS"}) {
				return true
			}
		}
	}
	return false
}

// isQTChapterTrack reports whether s is an MP4/MOV chapter text track: a data stream whose
// sample entry is 'text' (a subtitle track is 'tx3g' and typed subtitle).
func isQTChapterTrack(s Stream) bool { return s.CodecType == "data" && s.CodecTag == "text" }

// mkvTrackID is s's mkvmerge track id: its position among the file's tracks. ffprobe lists
// Matroska attachments as streams too, but they are not tracks.
func mkvTrackID(p Probe, s Stream) int {
	n := 0
	for _, st := range p.Streams {
		if st.Index == s.Index {
			return n
		}
		if st.CodecType != "attachment" {
			n++
		}
	}
	return -1
}

func flag(v int) string {
	if v != 0 {
		return "1"
	}
	return "0"
}
