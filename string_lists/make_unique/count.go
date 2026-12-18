package make_unique

// Erwartet eine Liste von Strings sowie einen String, der gezählt werden soll.
// Liefer die Anzahl der Vorkommen des gesuchten Strings in der Liste.
func Count(strings []string, search string) int {
	count := 0
	if len(strings) == 0 {

		return count
	}

	for i := range strings {
		if strings[i] == search {
			count++
		}
	}
	return count
}
