// Package workname owns the names Holodex gives the working files it keeps beside a media file,
// and the file-name length limits they leave (docs/specs/file-rename.md P0-4, HOLODEX-655). A new
// working name, or a tool that adds its own suffix, is added here so the limits drop to match.
package workname

// MaxBytes is the longest file name, in bytes, the common volumes allow (NAME_MAX).
const MaxBytes = 255

// Suffixes Holodex appends to a media file's name for its working files.
const (
	Tmp  = ".holodex-tmp"             // writeback's and maintenance's working copy
	New  = ".holodex-new"             // a rebuilt candidate, before the swap
	Held = ".holodex-orig"            // the original, held beside the file after a swap
	Cut  = ".holodex-cut.holodex-tmp" // trim's cut, before the rebuild
	Tags = ".tags.xml"                // mkvpropedit's tags file, beside writeback's Tmp
)

// exiftoolTmp is the suffix exiftool adds to a file it rewrites.
const exiftoolTmp = "_exiftool_tmp"

// restingChains are the working names a file sitting in the library gets, beside its own name:
// writeback on it, and maintenance rebuilding it.
var restingChains = []string{Tmp, Tmp + exiftoolTmp, Tmp + Tags, New, New + exiftoolTmp, Held, Cut}

// buildingChains are the working names a file being built at <target>.holodex-new gets, beside
// the target's name: exiftool restores an MP4's tags on it, and a Matroska edition is written into
// it through writeback (mkvpropedit, or ffmpeg) before the swap.
var buildingChains = []string{New + exiftoolTmp, New + New, New + Tmp + Tags}

// MaxName is the longest name a file at rest may have so every working name beside it still fits.
var MaxName = MaxBytes - longest(restingChains)

// MaxBuiltName is the longest name of a file Holodex builds beside a new candidate (a trim edition).
var MaxBuiltName = min(MaxName, MaxBytes-longest(buildingChains))

func longest(chains []string) int {
	n := 0
	for _, c := range chains {
		n = max(n, len(c))
	}
	return n
}
