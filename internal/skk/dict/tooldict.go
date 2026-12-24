package dict

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type ToolDict struct {
	date    time.Time
	table   map[string]string
	loaded  bool
	removed map[string]bool
}

func NewToolDict(r io.Reader) (*ToolDict, error) {
	table := map[string]string{}
	err := Load(r, table)
	if err != nil {
		return nil, err
	}
	return &ToolDict{
		table:   table,
		loaded:  false,
		removed: map[string]bool{},
	}, nil
}

func (d *ToolDict) Finish(save bool) error {
	return nil
}

func (d *ToolDict) Lookup(reading string) ([]string, error) {
	seq, ok := d.table[reading]
	if !ok {
		return []string{}, nil
	}
	return ParseSeq(string(seq))
}

func (d *ToolDict) Add(reading, word string) error {
	if reading == "" || word == "" {
		return fmt.Errorf("reading or word is null string")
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

func (d *ToolDict) Remove(reading, word string) error {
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

func (d *ToolDict) SaveSorted(w io.Writer) error {
	return save(w, d.table, true)
}

func (d *ToolDict) Sort() error {
	for reading, seq := range d.table {
		sorted, err := sortSeq(seq)
		if err != nil {
			return err
		}
		d.table[reading] = sorted
	}

	return nil
}
