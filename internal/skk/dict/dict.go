package dict

import "errors"

type Dict interface {
	Finish(save bool) error
	Lookup(reading string) ([]string, error)
}

type UserDict interface {
	Dict
	Add(reading, word string) error
	Remove(reading, word string) error
	Sync() error
}

type Dicts struct {
	d    []Dict
	ud   UserDict
	diff UserDict
}

func (dicts *Dicts) Lookup(reading string) ([]string, error) {
	total := make([]string, 0)
	m := map[string]bool{}
	if dicts.ud != nil {
		cands, err := dicts.ud.Lookup(reading)
		if err != nil {
			return nil, err
		}
		for _, c := range cands {
			_, ok := m[c]
			if ok {
				continue
			}
			total = append(total, c)
			m[c] = true
		}
	}
	for _, d := range dicts.d {
		cands, err := d.Lookup(reading)
		if err != nil {
			return nil, err
		}
		for _, c := range cands {
			_, ok := m[c]
			if ok {
				continue
			}
			total = append(total, c)
			m[c] = true
		}
	}
	return total, nil
}

func (dicts *Dicts) Add(reading, word string) error {
	return dicts.ud.Add(reading, word)
}

func (dicts *Dicts) Remove(reading, word string) error {
	return dicts.ud.Remove(reading, word)
}

func (dicts *Dicts) AddDict(d Dict) {
	dicts.d = append(dicts.d, d)
}

func (dicts *Dicts) SetUserDict(ud UserDict) {
	dicts.ud = ud
}

func (dicts *Dicts) SetDiffDict(diff UserDict) {
	dicts.diff = diff
}

func (dicts *Dicts) AddDiff(reading, word string) error {
	return dicts.diff.Add(reading, word)
}

func (dicts *Dicts) RemoveDiff(reading, word string) error {
	return dicts.diff.Remove(reading, word)
}

func (dicts *Dicts) Finish(save bool) error {
	var totalErr error
	if dicts.ud != nil {
		if err := dicts.ud.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	if dicts.diff != nil {
		if err := dicts.diff.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	for _, d := range dicts.d {
		if err := d.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	return totalErr
}

func (dicts *Dicts) Sync() error {
	err := dicts.ud.Sync()
	if err != nil {
		return err
	}
	err = dicts.diff.Sync()
	if err != nil {
		return err
	}
	return nil
}
