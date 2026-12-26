package tool

import (
	"bufio"
	"errors"
	"os"
	"sort"
)

func Write(out *os.File, list []string) (totalErr error) {
	writer := bufio.NewWriter(out)
	defer func() {
		if err := writer.Flush(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()
	for _, item := range list {
		_, err := writer.WriteString(item + "\n")
		if err != nil {
			return err
		}
	}

	return totalErr
}

func SortAndWrite(out *os.File, list []string) (totalErr error) {
	uniq := map[string]struct{}{}
	for _, item := range list {
		uniq[item] = struct{}{}
	}
	sorted := []string{}
	for item := range uniq {
		sorted = append(sorted, item)
	}
	sort.Strings(sorted)

	return Write(out, sorted)
}
