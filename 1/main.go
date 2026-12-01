package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main(){
	file, err := os.Open("input.txt")
	if err != nil{
		fmt.Println("Error opening the file: ", err)
		os.Exit(1)
	}
	defer file.Close()

	idMap := make(map[int]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		if len(text) == 0{
			break
		}

		id, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println(err)
		}

		if count, ok := idMap[id]; ok{
			idMap[id] = count+1
		} else {
			idMap[id] = 1
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}


	keys := make([]int, 0, len(idMap))

	for key := range idMap {
		keys = append(keys, key)	
	}

	sort.Slice(keys, func(i, j int) bool {
		return idMap[keys[i]] > idMap[keys[j]]
	})
	
	keyCount := len(keys)

	fmt.Println("The 3 most common IDs are: ", keys[0], keys[1], keys[2])
	fmt.Println("Product: ", keys[0] * keys[1] * keys[2])

	fmt.Println("The 3 least common IDs are: ", keys[keyCount-1], keys[keyCount-2], keys[keyCount-3])
	fmt.Println("Product: ", keys[keyCount-1]*keys[keyCount-2]*keys[keyCount-3])
}
