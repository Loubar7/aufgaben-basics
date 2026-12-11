package triangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawTriangle(length int, inner, outer string) {
	fmt.Println(outer)
	line := 2
	fmt.Print(outer)
	fmt.Println(outer)
	line++
	ninner := 0
	for line < length {
		ninner++
		fmt.Print(outer)
		for ix := 0; ix < ninner; ix++ {
			fmt.Print(inner)
		}
		fmt.Println(outer)

		line++
	}
	if line == length {
		fmt.Print(outer)
		for ix := 0; ix < length-2; ix++ {
			fmt.Print(outer)
		}
		fmt.Println(outer)
	}
}
