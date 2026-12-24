package dict

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
)

type MemDict struct {
	path    string
	date    time.Time
	table   map[string]string
	loaded  bool
	removed map[string]bool
}

func NewMemDict(path string) *MemDict {
	return &MemDict{
		path:    path,
		table:   map[string]string{},
		loaded:  false,
		removed: map[string]bool{},
	}
}

func (d *MemDict) ensureLoaded() error {
	if d.loaded {
		return nil
	}

	r, err := os.Open(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		// does not exist
		d.loaded = true
		return nil
	}
	if err != nil {
		return err
	}
	defer r.Close()
	err = Load(r, d.table)
	if err != nil {
		return err
	}

	d.date = time.Now()
	d.loaded = true
	return nil
}

func (d *MemDict) loadOld() (map[string]string, error) {
	info, err := os.Stat(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		// does not exist
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.ModTime().After(d.date) {
		// not modified
		return map[string]string{}, nil
	}

	r, err := os.Open(d.path)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	table := map[string]string{}
	err = Load(r, table)
	if err != nil {
		return nil, err
	}

	return table, nil
}

func (d *MemDict) Finish(save bool) error {
	if !d.loaded {
		return nil
	}
	if !save {
		return nil
	}

	table, err := d.loadOld()
	if err != nil {
		return err
	}
	for reading, seq := range table {
		cands, err := ParseSeq(seq)
		if err != nil {
			cands = nil
		}
		mycands, err := d.Lookup(reading)
		if err != nil {
			mycands = nil
		}
		for i := len(cands) - 1; i >= 0; i-- {
			cand := cands[i]
			found := false
			for _, mycand := range mycands {
				if cand == mycand {
					found = true
					break
				}
			}
			if !found {
				_, ok := d.removed[reading+" "+cand]
				if !ok {
					d.Add(reading, cand)
				}
			}
		}
	}

	temp := d.path + ".temp"
	w, err := os.Create(temp)
	if err != nil {
		return err
	}
	err = Save(w, d.table)
	if err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return os.Rename(temp, d.path)
}

func (d *MemDict) Lookup(reading string) ([]string, error) {
	err := d.ensureLoaded()
	if err != nil {
		return []string{}, err
	}

	seq, ok := d.table[reading]
	if !ok {
		return []string{}, nil
	}
	return ParseSeq(string(seq))
}

func removeElem(list []string, elem string) []string {
	for i, s := range list {
		if s == elem {
			n := []string{}
			n = append(n, list[:i]...)
			if i+1 < len(list) {
				n = append(n, list[i+1:]...)
			}
			return n
		}
	}
	return list
}

func (d *MemDict) Add(reading, word string) error {
	if reading == "" || word == "" {
		return fmt.Errorf("reading or word is null string")
	}

	err := d.ensureLoaded()
	if err != nil {
		return err
	}

	cands, err := d.Lookup(reading)
	if err != nil {
		return err
	}
	cands = removeElem(cands, word)

	buf := strings.Builder{}
	buf.WriteRune('/')
	buf.WriteString(Escape(word))
	for _, cand := range cands {
		buf.WriteRune('/')
		buf.WriteString(Escape(cand))
	}
	buf.WriteRune('/')

	d.table[reading] = buf.String()

	delete(d.removed, reading+" "+word)

	return nil
}

func (d *MemDict) Remove(reading, word string) error {
	err := d.ensureLoaded()
	if err != nil {
		return err
	}

	cands, err := d.Lookup(reading)
	if err != nil {
		return err
	}
	if len(cands) < 1 {
		return nil
	}

	cands = removeElem(cands, word)

	d.removed[reading+" "+word] = true

	if len(cands) < 1 {
		delete(d.table, reading)
		return nil
	}

	buf := strings.Builder{}
	for _, cand := range cands {
		buf.WriteRune('/')
		buf.WriteString(Escape(cand))
	}
	buf.WriteRune('/')

	d.table[reading] = buf.String()
	return nil
}

func (d *MemDict) Sync() error {
	err := d.Finish(true)
	if err != nil {
		return err
	}

	d.table = map[string]string{}
	d.loaded = false
	d.removed = map[string]bool{}
	return nil
}

func (d *MemDict) SaveSorted(w io.Writer) error {
	return save(w, d.table, true)
}

func (d *MemDict) Sort() error {
	err := d.ensureLoaded()
	if err != nil {
		return err
	}

	for reading, seq := range d.table {
		sorted, err := sortSeq(seq)
		if err != nil {
			return err
		}
		d.table[reading] = sorted
	}

	return nil
}
