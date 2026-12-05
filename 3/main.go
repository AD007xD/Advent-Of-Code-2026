package main

import (
	"bufio"
	"fmt"
	"os"
)

type coords struct {
	x, y int
}

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	treeCoords := make([]coords, 0)
	for y, line := range lines {
		for x, cell := range line {
			if cell == '#' {
				treeCoords = append(treeCoords, coords{x, y})
			}
		}
	}

	rotatedCount := 0
	squareCount := 0
	for i := range len(treeCoords) - 3 {
		a := treeCoords[i]

		for j := i + 1; j < len(treeCoords)-2; j++ {
			b := treeCoords[j]

			ab := coords{a.x - b.x, a.y - b.y}

			for k := j + 1; k < len(treeCoords)-1; k++ {
				d := treeCoords[k]

				da := coords{d.x - a.x, d.y - a.y}

				rot1 := coords{-ab.y, ab.x}
				rot2 := coords{ab.y, -ab.x}

				if da != rot1 && da != rot2 {
					continue
				}

				if ab.x*da.x+ab.y*da.y != 0 {
					continue
				}

				for l := k + 1; l < len(treeCoords); l++ {
					c := treeCoords[l]
					bc := coords{b.x - c.x, b.y - c.y}

					if bc != (coords{-da.x, -da.y}) {
						continue
					}

					if ab.x*bc.x+ab.y*bc.y != 0 {
						continue
					}

					rotatedCount++
					if ab.x == 0 || ab.y == 0 {
						squareCount++
					}
				}
			}
		}
	}
	fmt.Println("Square count: ", squareCount)
	fmt.Println("Rotated Square count: ", rotatedCount)
}
