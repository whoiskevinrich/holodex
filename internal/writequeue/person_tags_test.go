package writequeue_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

// F98 (HOLODEX-690): the worker's half of saving an actor's tags. testing-strategy §58.

// genreFile is a queue over one pretend file that holds only a Genre list.
type genreFile struct {
	t      *testing.T
	r      *repo.Repo
	q      *writequeue.Queue
	id     int64
	mu     sync.Mutex
	genres []string
	fail   bool
	during []string // the record as it stood while the file was being written
}

func newGenreFile(t *testing.T, genres ...string) *genreFile {
	t.Helper()
	f := &genreFile{t: t, r: newRepo(t), genres: genres}
	f.id = seedVideo(t, f.r, "Matroska")
	f.q = writequeue.New(f.r, func(ctx context.Context, _ string, fields []writeback.FieldWrite) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.during, _ = f.r.PersonFileTags(ctx, f.id)
		if f.fail {
			return errors.New("disk full")
		}
		for _, w := range fields {
			if w.TagName == "Genre" {
				f.genres = slices.Clone(w.Values)
			}
		}
		return nil
	}, testLogger(), 1, "")
	writequeue.SetFileReaders(f.q,
		func(context.Context, string, string) (map[string][]string, error) { return nil, nil },
		func(context.Context, string, []writeback.Mapped) (map[string]string, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return map[string]string{"genres": strings.Join(f.genres, model.MultiValueSep)}, nil
		})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	f.q.Start(ctx)
	return f
}

// settled waits until n jobs have finished.
func (f *genreFile) settled(n int) {
	f.t.Helper()
	waitFor(f.t, func() bool {
		runs, _ := f.r.ListJobRuns(context.Background(), 50)
		return len(runs) >= n
	})
}

func (f *genreFile) want(genres, record string) {
	f.t.Helper()
	f.mu.Lock()
	got := strings.Join(f.genres, ",")
	f.mu.Unlock()
	rec, err := f.r.PersonFileTags(context.Background(), f.id)
	if err != nil {
		f.t.Fatal(err)
	}
	if got != genres || strings.Join(rec, ",") != record {
		f.t.Errorf("file = %q record = %q, want %q and %q", got, strings.Join(rec, ","), genres, record)
	}
}

func genresJob(person []string, values ...string) []writequeue.JobField {
	return []writequeue.JobField{{Field: "genres", Values: values, Source: "manual", Person: person}}
}

func TestPersonTags_RecordedBeforeTheWriteAndExactAfter(t *testing.T) {
	f := newGenreFile(t, "heist")
	ctx := context.Background()
	if err := f.r.SettlePersonFileTags(ctx, f.id, []string{"dancer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.q.Enqueue(ctx, f.id, genresJob([]string{"british"}, "heist", "british")); err != nil {
		t.Fatal(err)
	}
	f.settled(1)
	if !slices.Equal(f.during, []string{"dancer", "british"}) {
		t.Errorf("record during the write = %v, want the old and the new names", f.during)
	}
	f.want("heist,british", "british")

	// A failed write leaves extra names, never missing ones.
	f.mu.Lock()
	f.fail = true
	f.mu.Unlock()
	if _, err := f.q.Enqueue(ctx, f.id, genresJob([]string{"singer"}, "heist", "singer")); err != nil {
		t.Fatal(err)
	}
	f.settled(2)
	f.want("heist,british", "british,singer")
}

// Undo restores the file and whose tag each one was, and undoing the undo does too.
func TestPersonTags_UndoRestoresTheRecord(t *testing.T) {
	f := newGenreFile(t, "heist")
	ctx := context.Background()
	for i, job := range [][]writequeue.JobField{
		genresJob([]string{"british"}, "heist", "british"),
		genresJob(nil, "heist"),
	} {
		if _, err := f.q.Enqueue(ctx, f.id, job); err != nil {
			t.Fatal(err)
		}
		f.settled(i + 1)
	}
	f.want("heist", "")
	for i, want := range [][2]string{{"heist,british", "british"}, {"heist", ""}} {
		runs, err := f.r.ListJobRuns(ctx, 50)
		if err != nil {
			t.Fatal(err)
		}
		newest := slices.MaxFunc(runs, func(a, b model.JobRun) int { return int(a.ID - b.ID) })
		if _, err := f.q.Revert(ctx, newest.BatchID); err != nil {
			t.Fatal(err)
		}
		f.settled(i + 3)
		f.want(want[0], want[1])
	}
}

// A clear of a file that already has no Genre writes nothing and still empties the record.
func TestPersonTags_NothingToWriteStillSettles(t *testing.T) {
	f := newGenreFile(t)
	ctx := context.Background()
	if err := f.r.SettlePersonFileTags(ctx, f.id, []string{"british"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.q.Enqueue(ctx, f.id, genresJob(nil)); err != nil {
		t.Fatal(err)
	}
	f.settled(1)
	f.want("", "")
	if f.during != nil {
		t.Error("the file was written")
	}
}
