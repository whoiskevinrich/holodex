package api

import "context"

// SetBootDrain pins the boot-drain flag (ADR-112 D2) so a test can observe a
// request arriving mid-drain without racing a real background drain.
func (h *Handlers) SetBootDrain(running bool) { h.bootDrain.Store(running) }

// SyncFilmYear runs the film year fill that a change to a film ends with.
func (h *Handlers) SyncFilmYear(ctx context.Context, id int64) { h.syncFilmYear(ctx, id) }
