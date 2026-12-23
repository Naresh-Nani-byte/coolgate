package policy

import (
	"testing"
	"time"
)

type cooldownCase struct {
	name      string
	published time.Time
	want      bool
}

func TestIsMature(t *testing.T) {
	now := time.Date(2026, time.April, 15, 12, 0, 0, 0, time.UTC)
	cooldown := 7 * 24 * time.Hour
	tests := []cooldownCase{
		{name: "1 hour ago", published: now.Add(-1 * time.Hour), want: false},
		{name: "6 days ago", published: now.Add(-6 * 24 * time.Hour), want: false},
		{name: "7 days ago", published: now.Add(-7 * 24 * time.Hour), want: true},
		{name: "30 days ago", published: now.Add(-30 * 24 * time.Hour), want: true},
		{name: "1 hour future", published: now.Add(1 * time.Hour), want: false},
		{name: "zero time", published: time.Time{}, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsMature(tc.published, now, cooldown)
			assertIsTrusted(t, got, tc.want)
		})
	}
}

func assertIsTrusted(t testing.TB, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
