// Package purge runs the F24 grace-period sweep (ADR-037): it hard-deletes media
// items whose owner-initiated soft-delete has aged past the grace window, removing
// the file from disk (when enabled) and then the row (whose junctions/FTS clean up
// via ON DELETE CASCADE). Trashed films (F78) are swept on the same pass and grace:
// their image directory goes, then the row. It is a dedicated ticker — independent
// of the scanner's clock and able to run even when scanning is disabled — recording
// each pass in the activity history (ADR-028, kind=purge), exactly like a scan.
// Before the expiry sweep, each pass also sends videos whose file has been missing for
// longer than the owner's limit to Trash (F95); a video trashed while missing is purged
// without touching disk.
package purge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"time"

	"holodex/internal/filmimage"
	"holodex/internal/model"
	"holodex/internal/repo"
)

// Repo is the slice of the repository the purger needs (kept narrow for testing).
type Repo interface {
	ExpiredSoftDeleted(ctx context.Context, cutoff time.Time) ([]repo.TrashItem, error)
	PurgePath(ctx context.Context, id int64) (path string, missing bool, err error)
	SoftDelete(ctx context.Context, id int64) error
	HardDelete(ctx context.Context, id int64) error

	ExpiredSoftDeletedFilms(ctx context.Context, cutoff time.Time) ([]repo.TrashItem, error)
	SoftDeleteFilm(ctx context.Context, id int64) error
	HardDeleteFilm(ctx context.Context, id int64) error

	RecordJobRun(ctx context.Context, run model.JobRun) error
	GetHeldOriginal(ctx context.Context, videoID int64) (*repo.HeldOriginal, error)
	GetVideoMaintenanceStatus(ctx context.Context, videoID int64) (repo.MaintenanceStatus, error)

	MissingDue(ctx context.Context, cutoff time.Time) ([]repo.MissingVideo, error)
	MissingHeldBack(ctx context.Context, cutoff time.Time, limit, offset int) ([]repo.MissingVideo, int, error)
	TrashMissing(ctx context.Context, id int64, cutoff time.Time) (bool, error)
}

// Config carries the purge knobs (from the app config, in seconds upstream).
type Config struct {
	Grace        time.Duration // soft-deleted items older than this auto-purge; 0 disables auto-purge
	Interval     time.Duration // how often the sweep runs
	RemoveFiles  bool          // whether purge unlinks a media file (false = DB-only)
	FilmImageDir string        // where film images live; "" skips their removal
	// MissingAfterDays reads the owner's limit for missing videos (F95,
	// missing_trash_after_days) on every pass, so a change applies on the next tick.
	// nil or a value <= 0 turns the trash step off.
	MissingAfterDays func() int
}

// stat is os.Stat, a variable so a test can inject an error that isn't "not found".
var stat = os.Stat

// Purger sweeps expired soft-deletes. Construct with New, then Run on a goroutine.
type Purger struct {
	repo Repo
	cfg  Config
	log  *slog.Logger
}

// New builds a Purger. A nil logger is replaced with the default.
func New(r Repo, cfg Config, log *slog.Logger) *Purger {
	if log == nil {
		log = slog.Default()
	}
	return &Purger{repo: r, cfg: cfg, log: log}
}

// Run drives the periodic sweep until ctx is cancelled. The interval clamps to a
// sane minimum so a misconfigured zero doesn't busy-loop.
func (p *Purger) Run(ctx context.Context) {
	interval := p.cfg.Interval
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.Sweep(ctx)
		}
	}
}

// Sweep runs one pass: first the F95 trash step (missing videos past the owner's limit go to
// Trash), then the grace-period purge of every soft-deleted media item and film. With
// Grace == 0 auto-purge is disabled (items linger in Trash until the owner purges
// manually), but the trash step still runs. A pass that did nothing records no run.
func (p *Purger) Sweep(ctx context.Context) {
	start := time.Now()
	trashed, held := p.trashMissing(ctx, start)

	var purged, failed int
	if p.cfg.Grace > 0 {
		purged, failed = p.purgeExpired(ctx, start.Add(-p.cfg.Grace))
	}
	if trashed == 0 && purged == 0 && failed == 0 {
		return // nothing done — stay quiet (no empty job_runs noise)
	}
	p.record(ctx, start, model.TriggerPeriodic, purged, failed, missingDetail(trashed, held))
}

// purgeExpired hard-deletes every soft-deleted media item and film at or before cutoff.
func (p *Purger) purgeExpired(ctx context.Context, cutoff time.Time) (purged, failed int) {
	items, err := p.repo.ExpiredSoftDeleted(ctx, cutoff)
	if err != nil {
		p.log.Warn("purge: list expired failed", "err", err)
		return 0, 0
	}
	films, err := p.repo.ExpiredSoftDeletedFilms(ctx, cutoff)
	if err != nil {
		// Films never hold up the media purge that predates them.
		p.log.Warn("purge: list expired films failed", "err", err)
		films = nil
	}
	tally := func(kind string, id int64, err error) {
		if err != nil {
			failed++
			p.log.Warn("purge: item failed", "kind", kind, "id", id, "err", err)
		} else {
			purged++
		}
	}
	for _, it := range items {
		tally(repo.TrashKindMedia, it.ID, p.purgeItem(ctx, it.ID, it.FilePath, it.Missing))
	}
	for _, f := range films {
		tally(repo.TrashKindFilm, f.ID, p.purgeFilm(ctx, f.ID))
	}
	return purged, failed
}

// trashMissing is the F95 trash step: every work-free video missing for longer than the
// owner's limit goes to Trash, but only after one more look at its path says "no such
// file" (P0-3). Any other answer, a present file included, leaves the row for a later
// pass. held counts the videos past the limit that carry owner work and stay (P0-4).
func (p *Purger) trashMissing(ctx context.Context, now time.Time) (trashed, held int) {
	if p.cfg.MissingAfterDays == nil {
		return 0, 0
	}
	days := p.cfg.MissingAfterDays()
	if days <= 0 {
		return 0, 0
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	due, err := p.repo.MissingDue(ctx, cutoff)
	if err != nil {
		p.log.Warn("purge: list missing failed", "err", err)
		return 0, 0
	}
	for _, m := range due {
		if _, err := stat(m.FilePath); !errors.Is(err, fs.ErrNotExist) {
			if err != nil {
				p.log.Warn("purge: missing video's path unreadable; keeping it", "id", m.ID, "err", err)
			}
			continue
		}
		ok, err := p.repo.TrashMissing(ctx, m.ID, cutoff)
		if err != nil {
			p.log.Warn("purge: trash missing failed", "id", m.ID, "err", err)
			continue
		}
		if ok {
			trashed++
		}
	}
	if _, held, err = p.repo.MissingHeldBack(ctx, cutoff, 0, 0); err != nil {
		p.log.Warn("purge: count held back failed", "err", err)
	}
	return trashed, held
}

// missingDetail is the purge row's detail line for the trash step (F95 P0-9). Empty when
// nothing went to Trash, so a pass that only purged reads as before.
func missingDetail(trashed, held int) string {
	if trashed == 0 {
		return ""
	}
	parts := []string{plural(trashed, "missing video sent to Trash", "missing videos sent to Trash")}
	if held > 0 {
		parts = append(parts, fmt.Sprintf("%d held back", held))
	}
	return strings.Join(parts, "; ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// PurgeNow hard-deletes a single item immediately, bypassing the grace period
// (F24.5 owner override). It first ensures the row is soft-deleted so a failed
// disk removal leaves a consistent Trash state to retry. Returns repo.ErrNotFound
// when the id is already gone; a disk-removal error otherwise (row left intact).
func (p *Purger) PurgeNow(ctx context.Context, id int64) error {
	path, missing, err := p.repo.PurgePath(ctx, id)
	if err != nil {
		return err // ErrNotFound or a query error
	}
	// Mark soft-deleted (idempotent) so that if the unlink fails the item is in
	// Trash and the periodic sweep / a retry can finish it — never a live row with
	// a half-removed file.
	if err := p.repo.SoftDelete(ctx, id); err != nil {
		return err
	}
	if err := p.purgeItem(ctx, id, path, missing); err != nil {
		return err
	}
	p.record(ctx, time.Now(), model.TriggerManual, 1, 0, "")
	return nil
}

// PurgeFilmNow is PurgeNow for a film (F78 P0-3): works whether or not the film is
// already in Trash, and moves it there first so a failed image removal leaves it in
// Trash to retry rather than live with half its images gone.
func (p *Purger) PurgeFilmNow(ctx context.Context, id int64) error {
	if err := p.repo.SoftDeleteFilm(ctx, id); err != nil {
		return err // ErrNotFound when the film is already gone
	}
	if err := p.purgeFilm(ctx, id); err != nil {
		return err
	}
	p.record(ctx, time.Now(), model.TriggerManual, 1, 0, "")
	return nil
}

// purgeItem removes one item: the file first (when enabled), then the row. A file
// that is already gone counts as success (the desired end state is "removed"); a
// permission/read-only failure aborts before the row delete, leaving the row
// soft-deleted for retry so disk and DB never desync (F24.8). A video trashed while its
// file was missing is removed from the library only: nothing at its path is touched,
// whatever RemoveFiles says, even a file that has since reappeared there (F95 P0-8).
func (p *Purger) purgeItem(ctx context.Context, id int64, path string, missing bool) error {
	if missing {
		// A maintenance job still in its lane holds the id; wait for it, as below.
		ms, err := p.repo.GetVideoMaintenanceStatus(ctx, id)
		if err != nil {
			return err
		}
		if ms.Pending {
			return errHeldUnsettled
		}
		// A held original mid-swap, mid-restore or mid-discard is still in flight: wait,
		// as settleHeldOriginal does. A settled one is left on disk with the file.
		if h, err := p.repo.GetHeldOriginal(ctx, id); err != nil {
			return err
		} else if h != nil && h.State != repo.HeldHeld {
			return errHeldUnsettled
		}
		return p.repo.HardDelete(ctx, id)
	}
	if err := p.settleHeldOriginal(ctx, id, path); err != nil {
		return err // leave the row soft-deleted, retry later
	}
	if p.cfg.RemoveFiles {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err // permission / read-only — leave the row soft-deleted, retry later
		}
	}
	return p.repo.HardDelete(ctx, id) // cascades the held_originals row
}

// errHeldUnsettled: a maintenance job is queued or running on the video, or its held original
// is mid-swap, mid-restore or mid-discard, or the journal disagrees with the file it belongs
// to. Purge waits (the lane drains; boot recovery settles a stuck row) rather than guess.
var errHeldUnsettled = errors.New("purge: held original not settled; retrying later")

// settleHeldOriginal deals with a video's held original (F77) before the video goes, following
// delete_remove_files: on, it is unlinked along with the file; off, purge deletes no media file,
// so it is put back over the flipped file and the original is what stays on disk.
func (p *Purger) settleHeldOriginal(ctx context.Context, id int64, path string) error {
	// A maintenance job queued or running on this file renames it; purging under it would
	// leave the worker swapping a file that no longer exists. Wait for the lane to drain.
	ms, err := p.repo.GetVideoMaintenanceStatus(ctx, id)
	if err != nil {
		return err
	}
	if ms.Pending {
		return errHeldUnsettled
	}
	h, err := p.repo.GetHeldOriginal(ctx, id)
	if err != nil || h == nil {
		return err
	}
	held := path + repo.HeldPathSuffix // re-derived, never trusted from the row
	if h.State != repo.HeldHeld || h.HeldPath != held {
		return errHeldUnsettled
	}
	fi, err := os.Lstat(held)
	if errors.Is(err, os.ErrNotExist) {
		return nil // already gone; the row cascades with the video
	} else if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return errHeldUnsettled // never rename or follow a planted link
	}
	if p.cfg.RemoveFiles {
		return os.Remove(held)
	}
	return os.Rename(held, path)
}

// purgeFilm removes one film: its image directory first, then the row — the same
// files-before-row order as purgeItem, so a failure never strands images on disk
// with no row left to retry from. Film images are app data under DATA_PATH, not the
// owner's media, so RemoveFiles (a read-only media mount knob) doesn't apply.
func (p *Purger) purgeFilm(ctx context.Context, id int64) error {
	if p.cfg.FilmImageDir != "" {
		if err := filmimage.RemoveAll(p.cfg.FilmImageDir, id); err != nil {
			return err
		}
	}
	return p.repo.HardDeleteFilm(ctx, id)
}

// record writes a job_runs row (kind=purge) so a purge pass appears in the activity
// history beside scans. Best-effort: a recording failure is logged, not fatal.
func (p *Purger) record(ctx context.Context, start time.Time, trigger string, purged, failed int, detail string) {
	status, msg := model.JobStatusOK, ""
	if failed > 0 {
		status = model.JobStatusErr
		msg = "one or more files could not be removed; left in Trash to retry"
	}
	finished := time.Now()
	run := model.JobRun{
		Kind:         model.JobKindPurge,
		Trigger:      trigger,
		Status:       status,
		StartedAt:    start.UTC(),
		FinishedAt:   finished.UTC(),
		DurationMs:   finished.Sub(start).Milliseconds(),
		Removed:      purged, // reuse the "removed" count column for purged items
		Errors:       failed,
		ErrorMessage: msg,
		Detail:       detail,
	}
	recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.repo.RecordJobRun(recCtx, run); err != nil {
		p.log.Warn("purge: record job run failed", "err", err)
	}
}
