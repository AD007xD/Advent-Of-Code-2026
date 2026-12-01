package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){
	file, err := os.Open("input.txt")
	if err != nil{
		fmt.Println("Error opening the file: ", err)
		os.Exit(1)
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fmt.Println(len(scanner.Text()), ": ", scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
