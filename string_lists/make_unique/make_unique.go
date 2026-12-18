package make_unique

import "strconv"

// Erwartet eine Liste von Strings.
// Hängt Zahlen an alle mehrfach vorkommenden Strings an, um sie eindeutig zu machen.
func MakeUnique(strings []string) []string {
	nBuchstaben := []int{}
	i := 0
	for i != len(strings) {
		nBuchstaben = append(nBuchstaben, Count(strings, strings[i]))
		i++
	}
	edited := make([]bool, len(strings))
	i = 0
	for i < len(nBuchstaben) {
		if !edited[i] && nBuchstaben[i] != 1 {
			original := strings[i]
			nummer := nBuchstaben[i]
			j := len(strings) - 1 // für jeden String wieder hinten anfangen
			for j >= 0 && nummer > 1 {
				if !edited[j] && strings[j] == original {
					strings[j] += "_" + strconv.Itoa(nummer) // Itoa statt string()
					nummer--                                 // von hinten nach vorne runterzählen
					edited[j] = true
				}
				j--
			}
		}
		i++ // läuft jetzt immer weiter, nicht nur im if
	}
	return strings
}

// REMARKS
// - Dies ist eine ähnliche Aufgabe wie das Zählen von Vorkommen in einer Liste.
//   Die innere Schleife macht i.W. das gleiche wie die Funktion `Count` aus der Aufgabe `count`.
//   Zusätzlich wird der Wert von `count` an den String angehängt, um ihn eindeutig zu machen.
