package repo

import (
	"context"
	"errors"
	"fmt"

	"holodex/internal/model"
)

// Similar people (F99, HOLODEX-696): the owner's links between two people who are alike. A
// link is two mirrored rows, written and deleted together. Nothing reads them but the person
// page.

// ErrSelfLink refuses linking a person to themselves.
var ErrSelfLink = errors.New("a person cannot be similar to themselves")

// LinkSimilarPeople links two people. Idempotent. ErrSelfLink if they are one person,
// ErrNotFound if either doesn't exist.
func (r *Repo) LinkSimilarPeople(ctx context.Context, personID, similarID int64) error {
	if personID == similarID {
		return ErrSelfLink
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	for _, id := range []int64{personID, similarID} {
		if err := r.PersonExists(ctx, id); err != nil {
			return err
		}
	}
	// One statement, so both directions are written or neither is.
	if _, err := r.db.ExecContext(ctx,
		`INSERT INTO similar_people (person_id, similar_id) VALUES (?1, ?2), (?2, ?1) ON CONFLICT DO NOTHING`,
		personID, similarID); err != nil {
		return fmt.Errorf("link similar people: %w", err)
	}
	return nil
}

// UnlinkSimilarPeople removes the link between two people, in both directions.
// ErrNotFound if they aren't linked.
func (r *Repo) UnlinkSimilarPeople(ctx context.Context, personID, similarID int64) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()

	res, err := r.db.ExecContext(ctx,
		`DELETE FROM similar_people WHERE (person_id = ?1 AND similar_id = ?2) OR (person_id = ?2 AND similar_id = ?1)`,
		personID, similarID)
	if err != nil {
		return fmt.Errorf("unlink similar people: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SimilarPeople returns the people linked to personID as the People list shows them: in the
// order of their shown names, without those it hides. Never nil.
func (r *Repo) SimilarPeople(ctx context.Context, personID int64) ([]model.Person, error) {
	return r.ListPeopleFiltered(ctx, NamedListFilter{SimilarTo: personID})
}
