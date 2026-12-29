package safefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWrite(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), "x.json")
	for _, text := range []string{"a longer first content", "short"} {
		if err := Write(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if raw, _ := os.ReadFile(name); string(raw) != text {
			t.Errorf("content = %q, want %q", raw, text)
		}
	}
	if err := WriteSync(name, []byte("last"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(name + Temp); err == nil {
		t.Error("the temporary file is still there")
	}
}

// What cannot be replaced stays, and nothing is left next to it.
func TestFailedWrite(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), "dir")
	if err := os.MkdirAll(filepath.Join(name, "full"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Write(name, []byte("x"), 0o600); err == nil {
		t.Fatal("a directory was replaced")
	}
	if _, err := os.Stat(name + Temp); err == nil {
		t.Error("the temporary file is still there")
	}
}
