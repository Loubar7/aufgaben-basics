package numbers

// Erwartet eine Zahl n und prüft, ob n eine Primzahl ist.
func IsPrime(n int) bool {
	/*i := 1
	Primc := 0
	for i <= n {
		if n%i == 0 {
			Primc++
		}
		i++
	}
	if Primc == 2 {
		return true
	} else {
		return false
	}*/
	return CountDivisors(n) == 2
}
