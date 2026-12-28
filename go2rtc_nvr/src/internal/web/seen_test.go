package web

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

// What is new belongs to a user, not to a device, and it survives a restart.
func TestSeenBelongsToTheUser(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	boss := users + ",system-admin"
	i.want("boss", boss, "PUT", "/api/users/ann", `{"name":"Ann","level":"view"}`, 200)
	seen := func(id, groups, method, path, body string) time.Time {
		var out struct{ Seen time.Time }
		if err := json.Unmarshal([]byte(i.want(id, groups, method, path, body, 200)), &out); err != nil {
			t.Fatal(err)
		}
		return out.Seen
	}
	if at := seen("ann", users, "GET", "/api/me", ""); !at.IsZero() {
		t.Errorf("before the first visit: %s", at)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if at := seen("ann", users, "POST", "/api/seen", `{"at":"`+old.Format(time.RFC3339)+`"}`); !at.Equal(old) {
		t.Errorf("time of the device: %s, want %s", at, old)
	}
	now := seen("ann", users, "POST", "/api/seen", `{}`)
	if time.Since(now) > time.Minute || now.After(time.Now()) {
		t.Errorf("seen at %s", now)
	}
	if at := seen("ann", users, "POST", "/api/seen", `{"at":"`+old.Format(time.RFC3339)+`"}`); !at.Equal(now) {
		t.Errorf("the time went back to %s", at)
	}
	if at := seen("ann", users, "POST", "/api/seen", `{"at":"2099-01-01T00:00:00Z"}`); at.After(time.Now()) {
		t.Errorf("seen in the future: %s", at)
	}
	if at := seen("boss", boss, "GET", "/api/me", ""); !at.IsZero() {
		t.Errorf("another user has seen it too: %s", at)
	}
	i.want("eve", users, "POST", "/api/seen", `{}`, 403)
}

func TestSeenIsStored(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "seen.json")
	at := time.Now().Truncate(time.Millisecond)
	openSeen(path).mark("ann", at)
	if got := openSeen(path).of("ann"); !got.Equal(at) {
		t.Errorf("after a restart: %s, want %s", got, at)
	}
}
