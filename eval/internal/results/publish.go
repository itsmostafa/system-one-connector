// Package results writes the files an eval run leaves behind.
package results

import (
	"errors"
	"io/fs"
	"os"
)

// Publish replaces the run at base. The old metadata goes first: score skips
// answers without it, so an interruption never mixes two runs.
func Publish(base string, meta []byte) error {
	if err := os.WriteFile(base+".meta.json.partial", append(meta, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Remove(base + ".meta.json"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(base+".jsonl.partial", base+".jsonl"); err != nil {
		return err
	}
	return os.Rename(base+".meta.json.partial", base+".meta.json")
}
