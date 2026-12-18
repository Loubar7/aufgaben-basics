package strings

// Erwartet einen String s und einen Buchstaben c.
// Prüft, ob c in s vorkommt.
func Contains(s string, c byte) bool {
	i := 0
	for i < len(s) {
		if s[i] == c {
			return true
		}
		i++
	}
	return false
}
