package rename

import (
	"errors"
	"path/filepath"
	"reflect"
	"sort"

	"holodex/internal/extract"
)

// Plan reasons (P0-7, P1-1). Each video has exactly one.
const (
	ReasonWillRename   = "will-rename"
	ReasonOutOfDate    = "out-of-date"
	ReasonAlreadyNamed = "already-named"
	ReasonNoTemplate   = "no-template"
	ReasonWontReadBack = "wont-read-back"
	ReasonClash        = "clash"
	ReasonBadName      = "bad-name"
	ReasonLocked       = "locked"
	ReasonHeld         = "held"
)

// Reasons lists every reason in the plan's filter order.
var Reasons = []string{ReasonWillRename, ReasonOutOfDate, ReasonAlreadyNamed, ReasonNoTemplate,
	ReasonWontReadBack, ReasonClash, ReasonBadName, ReasonLocked, ReasonHeld}

// Renames reports whether a reason is one an apply acts on.
func Renames(reason string) bool { return reason == ReasonWillRename || reason == ReasonOutOfDate }

// Record is what the journal says Holodex last wrote for a video.
type Record struct {
	NewName     string
	TokenValues map[string][]string
}

// Input is one video as the plan sees it.
type Input struct {
	ID     int64
	Path   string
	Values Values
	// Untitled is set when the title is only the file's name: it gives the values with another title.
	Untitled func(title string) Values
	Locked   bool
	Held     bool
	Last     *Record // nil when Holodex never named the file
}

// Change is one token whose value differs from the one Holodex last wrote (P0-12).
type Change struct {
	Token    string   `json:"token"`
	Recorded []string `json:"recorded"`
	Current  []string `json:"current"`
}

// Row is one video's line in the plan.
type Row struct {
	VideoID  int64
	Path     string
	Current  string
	Name     string // the final name; empty when there is none
	Template int    // index of the template that names it, -1 for none
	Reason   string
	BadName  string              // the bad-name chip, when Reason is bad-name
	Parsed   map[string][]string // the read-back, when Reason is wont-read-back
	HolderID int64               // the video keeping the plain name, when Name is disambiguated
	Written  map[string][]string
	Changes  []Change
}

// badNameCodes names each bad-name refusal for the plan chip.
var badNameCodes = []struct {
	err  error
	code string
}{
	{ErrReserved, "reserved"}, {ErrTrailing, "trailing"}, {ErrTooLong, "too-long"},
	{ErrInvalidText, "invalid-text"}, {ErrBadChar, "bad-char"}, {ErrEmptyName, "empty"},
	{ErrNotLocal, "not-local"},
}

// BadNameCode returns the chip for a bad-name error, or "" when err isn't one.
func BadNameCode(err error) string {
	for _, b := range badNameCodes {
		if errors.Is(err, b.err) {
			return b.code
		}
	}
	return ""
}

// Disk is what the collision half of the plan reads: every video row's path, whatever its state,
// and the folder listing.
type Disk struct {
	Paths   map[int64]string
	ListDir func(dir string) []string
}

// Plan computes every input's row. inRun reports whether a video that wants a new name is part of
// this run (a name it gives up counts as free); nil means every such video is.
func Plan(list []*Template, delimiter string, chars Characters, inputs []Input, disk Disk, inRun func(id int64) bool) []Row {
	rows := make([]Row, len(inputs))
	wantsByDir := map[string][]Want{}
	idx := map[int64]int{}
	for i, in := range inputs {
		cur := filepath.Base(in.Path)
		row := Row{VideoID: in.ID, Path: in.Path, Current: cur, Template: -1}
		n, err := in.build(list, delimiter, chars)
		row.Written = n.Written
		if n.Name != "" {
			row.Name, row.Template = n.Name, n.Index
		}
		var rb *ReadBackError
		switch {
		case in.Held:
			row.Reason = ReasonHeld
		case in.Locked:
			row.Reason = ReasonLocked
		case errors.Is(err, ErrNoTemplate):
			row.Reason = ReasonNoTemplate
		case errors.As(err, &rb):
			row.Reason, row.Parsed = ReasonWontReadBack, rb.Parsed
		case err != nil:
			row.Reason, row.BadName = ReasonBadName, BadNameCode(err)
		case n.Name == cur:
			row.Reason = ReasonAlreadyNamed
		default:
			if inRun == nil || inRun(in.ID) {
				dir := filepath.Dir(in.Path)
				wantsByDir[dir] = append(wantsByDir[dir], Want{VideoID: in.ID, Current: cur, Desired: n.Name})
			} else {
				row.Reason = ReasonWillRename // outside this run; settled when it runs
			}
		}
		rows[i], idx[in.ID] = row, i
	}

	tracked := map[string]map[string]int64{}
	for id, p := range disk.Paths {
		dir := filepath.Dir(p)
		if wantsByDir[dir] == nil {
			continue
		}
		if tracked[dir] == nil {
			tracked[dir] = map[string]int64{}
		}
		tracked[dir][FoldKey(filepath.Base(p))] = id
	}
	dirs := make([]string, 0, len(wantsByDir))
	for d := range wantsByDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		out := PlanFolder(FolderNames{Listing: disk.ListDir(dir), Tracked: tracked[dir]}, wantsByDir[dir])
		for id, o := range out {
			row := &rows[idx[id]]
			switch {
			case errors.Is(o.Err, ErrClash):
				row.Reason = ReasonClash
			case o.Err != nil:
				row.Reason, row.BadName = ReasonBadName, BadNameCode(o.Err)
			case o.Name == row.Current:
				row.Name, row.Reason = o.Name, ReasonAlreadyNamed
			default:
				row.Name, row.HolderID = o.Name, o.HolderID
			}
		}
	}

	for i, in := range inputs {
		row := &rows[i]
		if row.Reason != "" && row.Reason != ReasonWillRename {
			continue
		}
		if in.Last != nil && in.Last.NewName == row.Current {
			row.Reason, row.Changes = ReasonOutOfDate, changes(in.Last.TokenValues, row.Written)
		} else {
			row.Reason = ReasonWillRename
		}
	}
	return rows
}

// build gives the video's desired name. A file with no title tag follows the names endpoint's rule
// (P0-16), so its name is never repeated inside itself. A name that already holds other values has no
// usable title, so no template fits, unless the name was refused anyway: then that reason stands.
func (in Input) build(list []*Template, delimiter string, chars Characters) (Name, error) {
	plain, plainErr := Build(list, in.Values, delimiter, chars, filepath.Ext(in.Path))
	if in.Untitled == nil {
		return plain, plainErr
	}
	bare := StripDisambiguator(stem(in.Path)) // collisions are settled later
	untagged, _ := extract.LiftMarkers(bare)
	ext := filepath.Ext(in.Path)
	n, buildErr := Build(list, in.Untitled(untagged), delimiter, chars, ext)
	n, buildErr, _ = checkUntitled(list, delimiter, chars, bare+ext, untagged, n, buildErr,
		func(title string) (Values, error) { return in.Untitled(title), nil })
	var other *otherValuesError
	if !errors.As(buildErr, &other) {
		return n, buildErr
	}
	if plainErr != nil {
		return plain, plainErr
	}
	return Name{}, ErrNoTemplate
}

// Unmasked is the row a locked or held video would have without its lock or held original: whether
// its name matches, what it would be, or why it can't have one (P0-13). Names settle per folder, so
// only that folder is planned again.
func Unmasked(list []*Template, delimiter string, chars Characters, inputs []Input, disk Disk, id int64) (Row, bool) {
	dir, ok := "", false
	for _, in := range inputs {
		if in.ID == id {
			dir, ok = filepath.Dir(in.Path), true
		}
	}
	if !ok {
		return Row{}, false
	}
	var folder []Input
	at := 0
	for _, in := range inputs {
		if filepath.Dir(in.Path) != dir {
			continue
		}
		if in.ID == id {
			in.Locked, in.Held = false, false
			at = len(folder)
		}
		folder = append(folder, in)
	}
	return Plan(list, delimiter, chars, folder, disk, nil)[at], true
}

func changes(recorded, current map[string][]string) []Change {
	keys := map[string]bool{}
	for k := range recorded {
		keys[k] = true
	}
	for k := range current {
		keys[k] = true
	}
	var out []Change
	for k := range keys {
		if !reflect.DeepEqual(recorded[k], current[k]) {
			// A token on one side only must encode as [], not null (HOLODEX-635).
			out = append(out, Change{Token: k, Recorded: nonNil(recorded[k]), Current: nonNil(current[k])})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Token < out[j].Token })
	return out
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}
