package tool

import (
	"fmt"
	"io"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

type ToolDict struct {
	table map[string]string
}

func DynamicDictFromReader(r io.Reader) (*ToolDict, error) {
	table := map[string]string{}
	err := dict.Load(r, table)
	if err != nil {
		return nil, err
	}
	return &ToolDict{
		table: table,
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
	return dict.ParseSeq(string(seq))
}

func (d *ToolDict) Add(reading, word string) error {
	if reading == "" || word == "" {
		return fmt.Errorf("reading or word is empty")
	}

	cands, err := d.Lookup(reading)
	if err != nil {
		return err
	}
	cands = removeElem(cands, word)

	buf := strings.Builder{}
	buf.WriteRune('/')
	buf.WriteString(dict.Escape(word))
	for _, cand := range cands {
		buf.WriteRune('/')
		buf.WriteString(dict.Escape(cand))
	}
	buf.WriteRune('/')

	d.table[reading] = buf.String()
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

	if len(cands) < 1 {
		delete(d.table, reading)
		return nil
	}

	buf := strings.Builder{}
	for _, cand := range cands {
		buf.WriteRune('/')
		buf.WriteString(dict.Escape(cand))
	}
	buf.WriteRune('/')

	d.table[reading] = buf.String()
	return nil
}

func (d *ToolDict) Sort() error {
	return Sort(d.table)
}

func (d *ToolDict) Save(w io.Writer) error {
	return dict.Save(w, d.table)
}
