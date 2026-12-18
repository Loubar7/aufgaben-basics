package strings

// Erwartet zwei strings s1 und s2.
// Liefert einen String, der abwechselnd aus den Buchstaben des einen und des anderen
// Strings besteht.
func Zip(s1, s2 string) string {
	i := 0
	j := 0
	fertig := ""
	s1b := false // prüft ob ein string komplett übernommen wurde//
	s2b := false
	for !s1b || !s2b {
		if i <= len(s1)-1 {
			fertig += string(s1[i])
			i++
		} else {
			s1b = true
		}
		if j <= len(s2)-1 {
			fertig += string(s2[j])
			j++
		} else {
			s2b = true
		}
	}
	if s1b == true {
		for i < len(s1) {
			fertig += string(s1[i])
			i++
		}
	} else if s2b == true {
		for j < len(s2) {
			fertig += string(s2[j])
			j++
		}
	}
	return fertig
}
