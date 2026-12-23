package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	barcode := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		barcode += text
	}
	
	instCount := instructionLength(barcode)
	fmt.Println("instructionLength", instCount)
}

func instructionLength(barcode string) int {
	var length int
	for length = 1; length <= len(barcode); length++{
		valid := true
		for i := range barcode {
			if i < length || barcode[i] == '?'{
				continue
			} 

			if barcode[i%length] == '?'{
				for j := i%length; j < i; j += length{
					if barcode[i] != barcode[j] && barcode[j] != '?'{
						valid = false
						break
					}
				}
			} else if barcode[i] != barcode[i%length] {
				valid = false
				break
			}

		}

		if valid {
			return length
		}
	}
	
	return 0 
}
