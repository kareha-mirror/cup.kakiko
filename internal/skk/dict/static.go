package dict

type StaticDict struct {
	table map[string]string
}

func StaticFromString(data string) (*StaticDict, error) {
	table := map[string]string{}
	if err := LoadStr(data, table); err != nil {
		return nil, err
	}
	return &StaticDict{
		table: table,
	}, nil
}

func (d *StaticDict) Finish(save bool) error {
	return nil
}

func (d *StaticDict) Lookup(reading string) ([]string, error) {
	seq, ok := d.table[reading]
	if !ok {
		return []string{}, nil
	}
	return ParseSeq(string(seq))
}
