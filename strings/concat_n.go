package strings

// Erwartet zwei Strings s und sep sowie eine Zahl n.
// Liefert einen String, der aus n Kopien von s besteht, die duch sep getrennt werden.
func ConcatN(s, sep string, n int) string {
	var fertig string
	for n > 1 {
		fertig += s + sep
		n--
	}
	if n == 1 {
		fertig += s
	}
	return fertig
}
