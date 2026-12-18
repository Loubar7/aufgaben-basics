package strings

// Erwartet zwei Strings s1 und s2 und prüft, ob die beiden Anagramme voneinander sind.
// Ein Anagramm von s1 ist ein String, der exakt die gleichen Buchstaben wie s1
// enthält, aber nicht unbedingt in der gleichen Reihenfolge.
func IsAnagram(s1, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	} else {
		letters := make([]byte, 0)
		i := 0
		for i < len(s1) {
			letters = append(letters, s1[i])
			i++
		}
		l := 0
		for l < len(s2) {
			found := false
			i = 0
			for i < len(letters) {
				if s2[l] == letters[i] {
					letters = append(letters[:i], letters[i+1:]...)
					found = true
					break
				} else {
					i++
				}
			}
			if found == false {
				return false
			}
			l++
		}
	}
	return true
}

// Erwartet zwei Strings s1 und s2 und prüft, ob die beiden Anagramme voneinander sind.
// Ein Anagramm von s1 ist ein String, der exakt die gleichen Buchstaben wie s1
// enthält, aber nicht unbedingt in der gleichen Reihenfolge.
// Diese Funktion soll keinen Unterschied zwischen Groß- und Kleinschreibung machen.
func IsAnagramIgnoreCase(s1, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	} else {
		letters := make([]byte, 0)
		i := 0
		for i < len(s1) {
			letters = append(letters, s1[i])
			i++
		}
		l := 0
		for l < len(s2) {
			found := false
			i = 0
			for i < len(letters) {
				if s2[l] == letters[i] || s2[l] == letters[i]-32 || s2[l] == letters[i]+32 {
					letters = append(letters[:i], letters[i+1:]...)
					found = true
					break
				} else {
					i++
				}
			}
			if found == false {
				return false
			}
			l++
		}
	}
	return true
}
