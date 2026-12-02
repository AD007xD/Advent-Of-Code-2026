package main

import (
	"fmt"
	"os"
	"slices"
)

func main() {
	
	path := []byte{'r', 'o', 'y', 'g', 'b', 'v'} 
	robot_pos := 0
	waypoint := -1
	distance := 0
	data, err := os.ReadFile("input.txt")
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}
	//data := "roygbv"
	for _, b := range data{
		waypoint = slices.Index(path, byte(b))
		if waypoint < 0 {
			break
		}
		delta := waypoint - robot_pos
		
		//fmt.Printf("Robot: %c, Position: %d\n", path[robot_pos], robot_pos)
		//fmt.Printf("Waypoint: %c, Position: %d\n", byte(b), waypoint)
		//fmt.Printf("Delta: %d\n", delta)

		//fmt.Println()
		distance += delta
		if delta < 1 {
			distance += 6
		}
		robot_pos = waypoint
	}
	fmt.Println("Total distance travelled: ", distance)
}
