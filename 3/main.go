package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	
	file, err := os.Open("input.txt")
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}
	defer file.Close()
	length := 141 // 5 for test cases, 141 for puzzle input
	scanner := bufio.NewScanner(file)
	lines := make([]string, 0, length)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	fmt.Println("Size of matrix: ", len(lines))

	squareCount := 0
	for side := 1; side <= length; side++{
		for row := 0; row < length - side; row++{
			for col := 0; col < length - side; col++{
				a := lines[row][col]
				b := lines[row][col+side]
				c := lines[row+side][col]
				d := lines[row+side][col+side]

				if a != byte('#'){
					continue
				}

				if a == b && a == c && a == d {
					fmt.Println("Match!")
					// fmt.Printf("a: [%d][%d], b: [%d][%d]\n c: [%d][%d], d: [%d][%d]\n", row, col, row, col+side, row+side, col, row+side, col+side)
					squareCount++
				}
			}
		}
	}

	fmt.Println("Square count: ", squareCount)

}
