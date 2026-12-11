package rectangles

import "fmt"

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawRectangle(height, width int, inner, outer string) {
	line := 0
	if line == 0 {
		for ix := 0; ix < width-1; ix++ {
			fmt.Print(outer)
		}
		fmt.Println(outer)
		line++
	}

	for line < height-1 {
		fmt.Print(outer)
		for ix := 0; ix < width-2; ix++ {
			fmt.Print(inner)
		}
		fmt.Println(outer)
		line++
	}
	if line == height-1 {
		for ix := 0; ix < width-1; ix++ {
			fmt.Print(outer)
		}
		fmt.Println(outer)
	}
}

// REMARKS
// - Wenn Sie diese Aufgabe gelöst haben, können Sie die Aufgaben
//   für das Zeichnen von leeren und gefüllten Rechtecken sehr viel einfacher lösen.
