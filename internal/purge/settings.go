package purge

import (
	"errors"
	"strconv"
	"strings"

	"holodex/internal/settings"
)

// KeyMissingAfterDays is the owner's limit, in days, before a missing video goes to Trash on
// its own (F95 P0-2). 0 turns the trash step off.
const KeyMissingAfterDays = "missing_trash_after_days"

// MissingAfterDaysDefault is on out of the box (decided 2026-12-07).
const MissingAfterDaysDefault = 30

// SettingKeys declares the purge pass's owner-settable keys for the settings allowlist.
func SettingKeys() []settings.Key {
	return []settings.Key{{
		Name:    KeyMissingAfterDays,
		Default: strconv.Itoa(MissingAfterDaysDefault),
		Validate: func(v string) (string, error) {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 0 || n > 3650 {
				return "", errors.New("days must be a whole number from 0 to 3650")
			}
			return strconv.Itoa(n), nil
		},
	}}
}

// MissingAfterDays reads the limit from the store; an unparseable value (never stored, since
// the validator normalises every write) turns the step off rather than guessing.
func MissingAfterDays(s *settings.Store) func() int {
	return func() int {
		n, err := strconv.Atoi(s.Get(KeyMissingAfterDays))
		if err != nil {
			return 0
		}
		return n
	}
}
