package strings

// Erwartet einen String s und liefert einen neuen String,
// in dem jeder Buchstabe aus s zweimal hintereinander vorkommt.
func DuplicateChars(s string) string {
	fertig := ""
	i := 0
	for i < len(s) {
		for _ = range 2 {
			fertig += string(s[i])
		}
		i++
	}
	return fertig
}
