package strings

// Erwartet einen String s und einen Buchstaben c.
// Liefert die Position, an der c in s vorkommt.
// Liefert die Länge von s, falls c nicht in s vorkommt.
// Kommt c mehrfach vor, soll die erste Position geliefert werden.
func PositionOf(s string, c byte) int {
	i := 0
	if len(s) == 0 {
		return 0
	}
	for i < len(s) {
		if s[i] == c {
			return i
		}
		i++
	}

	return len(s)
}
