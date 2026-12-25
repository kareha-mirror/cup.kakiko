package tool

import (
	"bufio"
	"errors"
	"os"
	"sort"
)

func SortAndWrite(out *os.File, list []string) (totalErr error) {
	uniq := map[string]struct{}{}
	for _, item := range list {
		uniq[item] = struct{}{}
	}
	results := []string{}
	for item := range uniq {
		results = append(results, item)
	}
	sort.Strings(results)

	writer := bufio.NewWriter(out)
	defer func() {
		if err := writer.Flush(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()
	for _, result := range results {
		_, err := writer.WriteString(result + "\n")
		if err != nil {
			return err
		}
	}

	return totalErr
}
