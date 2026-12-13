package contains

// Erwartet einen String und eine Liste von Strings.
// Gibt true zurück, wenn der String in der Liste enthalten ist, ansonsten false.
func Contains(strings []string, search string) bool {
	if len(strings) == 0 {
		return false
	}
	i := 0
	for search != strings[i] {
		if i == len(strings)-1 {
			return false
		} else {
			i++
		}
	}
	return true
}
