package results

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPublish(t *testing.T) {
	base := filepath.Join(t.TempDir(), "run")
	write := func(suffix, s string) {
		if err := os.WriteFile(base+suffix, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".jsonl", "old")
	write(".meta.json", "old")
	write(".jsonl.partial", "new")
	if err := Publish(base, []byte("new")); err != nil {
		t.Fatal(err)
	}
	for suffix, want := range map[string]string{".jsonl": "new", ".meta.json": "new\n"} {
		if b, err := os.ReadFile(base + suffix); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v; want %q", suffix, b, err, want)
		}
	}

	// Interrupted between the renames: the old metadata must not survive.
	if err := Publish(base, []byte("newer")); err == nil {
		t.Fatal("published without answers")
	}
	if _, err := os.Stat(base + ".meta.json"); !os.IsNotExist(err) {
		t.Errorf("old metadata left beside unpublished answers: %v", err)
	}
}
