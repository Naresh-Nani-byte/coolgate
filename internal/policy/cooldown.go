package policy

import "time"

// IsMature returns true when the package version is old enough to trust.
func IsMature(published, now time.Time, cooldown time.Duration) bool {
	// if the registry has no publish time we should return false in order to avoid fail open
	if published.IsZero() {
		return false
	}
	// A future published time gives a negative age, so this returns false.
	age := now.Sub(published)
	// An age exactly equal to the cooldown counts as mature.
	return age >= cooldown
}
