package dict

import "fmt"

func Entry(reading, cand string) (string, bool) {
	if !IsValidReading(reading) {
		return "", false
	}
	if cand == "" {
		return "", false
	}
	if cand == reading {
		return "", false
	}
	return fmt.Sprintf("%s /%s/", reading, Escape(cand)), true
}

func AppendEntry(list []string, reading, cand string) []string {
	entry, ok := Entry(reading, cand)
	if !ok {
		return list
	}
	return append(list, entry)
}

func AppendFatEntry(list []string, reading, cand, kind string) []string {
	entry, ok := Entry(reading, cand)
	if !ok {
		return list
	}
	return append(list, fmt.Sprintf("%s ;%s", entry, kind))
}
