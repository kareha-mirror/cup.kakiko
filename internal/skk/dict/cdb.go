package dict

import "github.com/colinmarc/cdb"

type CDBDict struct {
	path string
	db   *cdb.CDB
}

func CDBFromPath(path string) *CDBDict {
	return &CDBDict{
		path: path,
		db:   nil,
	}
}

func (d *CDBDict) Finish(save bool) error {
	if d.db == nil {
		return nil
	}
	if err := d.db.Close(); err != nil {
		return err
	}
	d.db = nil
	return nil
}

func (d *CDBDict) getDb() (*cdb.CDB, error) {
	if d.db == nil {
		db, err := cdb.Open(d.path)
		if err != nil {
			return nil, err
		}
		d.db = db
	}
	return d.db, nil
}

func (d *CDBDict) Lookup(reading string) ([]string, error) {
	db, err := d.getDb()
	if err != nil {
		return []string{}, err
	}
	seq, err := db.Get([]byte(reading))
	if err != nil {
		return []string{}, err
	}
	return ParseSeq(string(seq))
}
