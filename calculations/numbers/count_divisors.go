package numbers

// Erwartet eine Zahl n >= 1 und liefert die Anzahl der Teiler dieser Zahl zurück.
func CountDivisors(n int) int {
	// TODO
	i := 1
	CD := 0
	for i <= n {
		if n%i == 0 {
			CD++
		}
		i++

	}
	return CD
}
