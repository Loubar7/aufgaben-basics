package strings

// Erwartet zwei Strings s und t und prüft, ob t in s als Teilstring vorkommt.
func ContainsSubstring(s, t string) bool {
	i := 0
	is := 0
	ispart := false
	for i < len(s) {
		if s[i] == t[is] {
			ispart = true
			break
		}
		i++
	}
	for ispart == true {
		i++
		is++
		if s[i] != t[is] {
			ispart = false
		}
		if i == len(s)-1 || is == len(t)-1 {
			break
		}
	}
	if ispart == false {
		return false
	} else {
		return true
	}
}
