package dict

type StrDict struct {
	table map[string]string
}

func NewStrDict(data string) *StrDict {
	table := map[string]string{}
	// TODO error
	LoadStr(data, table)
	return &StrDict{
		table: table,
	}
}

func (d *StrDict) Finish(save bool) error {
	return nil
}

func (d *StrDict) Lookup(reading string) ([]string, error) {
	seq, ok := d.table[reading]
	if !ok {
		return []string{}, nil
	}
	return ParseSeq(string(seq))
}
