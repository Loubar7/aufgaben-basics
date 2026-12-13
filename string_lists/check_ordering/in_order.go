package check_ordering

// Erwartet eine Liste von Strings und zwei einzelne Strings.
// Überprüft, ob die beiden Strings in der Liste in der gegebenen Reihenfolge vorkommen.
// Gibt `true` zurück, wenn das der Fall ist, ansonsten `false`.
func CheckOrdering(strings []string, first, second string) bool {
	// TODO
	if len(strings) == 0 {
		return false
	}
	i := 0
	vfirst := -1
	vsecond := -1
	for first != strings[i] {
		if i == len(strings)-1 {
			return false
		} else {
			i++
		}
	}
	vfirst = i
	i = 0
	for second != strings[i] {
		if i == len(strings)-1 {
			return false
		} else {
			i++
		}
	}
	vsecond = i

	if vfirst < vsecond {
		return true
	} else {
		return false
	}

}

// REMARKS
// - Diese Aufgabe ist eine komplexere Variante der Aufgabe "Prüfen, ob ein Element in einer Liste vorkommt".
// - Sie können die Lösung der einfachen Variante als Grundlage verwenden und diese entsprechend erweitern.
