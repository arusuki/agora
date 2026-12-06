package daemon

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Kept is a join that the daemon's file keeps: the join, and when it was
// handed.
type Kept struct {
	Since string `json:"since"`
	Join  Handed `json:"join"`
}

// file is daemon.json.
type file struct {
	Daemon int    `json:"daemon"`
	Joins  []Kept `json:"joins"`
}

// Load reads the joins of the file at path, in the order in which they were
// handed; none if it is missing. It refuses, naming it, a file that isn't
// JSON, whose daemon isn't Version, that has a key that it doesn't know at
// any depth, or a join that the daemon wouldn't take.
func Load(path string) ([]Kept, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the daemon's file: %w", err)
	}
	refuse := func(err error) error {
		return fmt.Errorf("%s isn't a file of this agora's daemon, as api/daemon.md describes it, and the daemon won't change it: %w; "+
			"start the daemon of the agora that wrote it, or move the file away, which drops its joins", path, err)
	}
	if err := isObject(data); err != nil {
		return nil, refuse(err)
	}
	var v struct {
		Daemon jsontext.Value `json:"daemon"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, refuse(describe(err))
	}
	if err := checkVersion(v.Daemon); err != nil {
		return nil, refuse(err)
	}
	var f file
	if err := json.Unmarshal(data, &f, json.RejectUnknownMembers(true)); err != nil {
		return nil, refuse(describe(err))
	}
	seen := map[Key]bool{}
	for i, k := range f.Joins {
		if _, err := time.Parse(time.RFC3339, k.Since); err != nil {
			return nil, refuse(fmt.Errorf("join %d: since %q isn't a time", i, k.Since))
		}
		if err := k.Join.Check(); err != nil {
			return nil, refuse(fmt.Errorf("join %d: %w", i, err))
		}
		if seen[k.Join.Key()] {
			return nil, refuse(fmt.Errorf("join %d: a second join of %s in room %s on %s", i, k.Join.Member, k.Join.Room, k.Join.Server))
		}
		seen[k.Join.Key()] = true
	}
	return f.Joins, nil
}

// Save writes the joins to the file at path, whole: to a new file in the
// same directory, readable and writable only by its owner, that it then
// renames over the old one, so that a daemon stopped while it writes leaves
// the file as it was.
func Save(path string, joins []Kept) error {
	if joins == nil {
		joins = []Kept{}
	}
	data, err := json.Marshal(file{Daemon: Version, Joins: joins}, jsontext.Multiline(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("writing the daemon's file: %w", err)
	}
	_, err = tmp.Write(append(data, '\n'))
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("writing the daemon's file %s: %w", path, err)
	}
	return nil
}
