package strings

// Erwartet einen String und prüft, ob er korrekte Klammerpaare enthält.
// D.h. der Eingabestring enthält Klammern '(' und ')'.
// Die Funktion soll nun prüfen, ob der String für jede öffnende Klammer auch eine
// schließende Klammer enthält.
// Außerdem darf es keine schließenden Klammern geben, für die es nicht vorher eine
// passende öffnende Klammer gegeben hat.
// Die Funktion soll true liefern, falls der String korrekt geklammert ist.
func CheckParentheses(s string) bool {
	i := 0
	Klammerauf := 0
	Klammerzu := 0
	for i < len(s) {
		if s[i] == '(' {
			Klammerauf++
		} else if s[i] == ')' {
			Klammerzu++
		}
		i++
	}
	if Klammerauf == Klammerzu {
		return true
	} else {
		return false
	}
}
