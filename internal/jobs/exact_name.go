package jobs

import (
	"os"
)

type jobDir struct {
	path string
	list func(string) ([]os.DirEntry, error)
}

func osDir(path string) jobDir { return jobDir{path: path, list: os.ReadDir} }

func exactEntry(entries []os.DirEntry, name string) bool {
	for _, entry := range entries {
		if entry.Name() == name {
			return true
		}
	}
	return false
}

func (d jobDir) requireExact(name string) error {
	exists, err := d.exists(name)
	if err != nil {
		return err
	}
	if !exists {
		return missingJobError{name}
	}
	return nil
}
