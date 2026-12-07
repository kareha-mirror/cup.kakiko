package skkdic

import "errors"

type Dic interface {
	Finish(save bool) error
	Lookup(reading string) ([]string, error)
}

type UserDic interface {
	Dic
	Add(reading, word string) error
	Remove(reading, word string) error
	Sync() error
}

type Dics struct {
	d    []Dic
	ud   UserDic
	diff UserDic
}

func (dics *Dics) Lookup(reading string) ([]string, error) {
	total := make([]string, 0)
	m := map[string]bool{}
	if dics.ud != nil {
		cands, err := dics.ud.Lookup(reading)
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
	for _, d := range dics.d {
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

func (dics *Dics) Add(reading, word string) error {
	return dics.ud.Add(reading, word)
}

func (dics *Dics) Remove(reading, word string) error {
	return dics.ud.Remove(reading, word)
}

func (dics *Dics) AddDic(d Dic) {
	dics.d = append(dics.d, d)
}

func (dics *Dics) SetUserDic(ud UserDic) {
	dics.ud = ud
}

func (dics *Dics) SetDiffDic(diff UserDic) {
	dics.diff = diff
}

func (dics *Dics) AddDiff(reading, word string) error {
	return dics.diff.Add(reading, word)
}

func (dics *Dics) RemoveDiff(reading, word string) error {
	return dics.diff.Remove(reading, word)
}

func (dics *Dics) Finish(save bool) error {
	var totalErr error
	if dics.ud != nil {
		if err := dics.ud.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	if dics.diff != nil {
		if err := dics.diff.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	for _, d := range dics.d {
		if err := d.Finish(save); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}
	return totalErr
}

func (dics *Dics) Sync() error {
	err := dics.ud.Sync()
	if err != nil {
		return err
	}
	err = dics.diff.Sync()
	if err != nil {
		return err
	}
	return nil
}
