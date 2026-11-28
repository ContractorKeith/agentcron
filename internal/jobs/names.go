package jobs

import (
	"fmt"
	"os"
	"strings"
)

type missingJobError struct{ name string }

func (e missingJobError) Error() string { return fmt.Sprintf("unknown job %q", e.name) }
func (e missingJobError) Unwrap() error { return os.ErrNotExist }

func CheckAvailable(dir, name string) error { return osDir(dir).checkAvailable(name) }

func (d jobDir) checkAvailable(name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	entries, err := d.list(d.path)
	if err != nil {
		return err
	}
	if exactEntry(entries, name+".toml") {
		return os.ErrExist
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), name+".toml") {
			return fmt.Errorf("a job file differing only in case exists: %s", entry.Name())
		}
	}
	return nil
}
