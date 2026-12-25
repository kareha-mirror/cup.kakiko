package tool

// remove element from list
func removeElem(list []string, elem string) []string {
	for i, s := range list {
		if s == elem {
			n := append([]string{}, list[:i]...)
			if i+1 < len(list) {
				n = append(n, list[i+1:]...)
			}
			return n
		}
	}
	return list
}
