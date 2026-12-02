package main

import (
	"fmt"
	"os"
	"slices"
)

func main() {
	
	path := []byte{'r', 'o', 'y', 'g', 'b', 'v'} 
	waypoint_count := make([]int, 6)	
	waypoint := -1
	robot_pos := 0
	distance := 0
	data, err := os.ReadFile("input.txt")
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}
	for _, b := range data{
		waypoint = slices.Index(path, byte(b))
		delta := waypoint - robot_pos
		if waypoint < 0 {
			break
		}

		distance += delta
		if delta < 1 {
			distance += 6
		}
		robot_pos = waypoint
		waypoint_count[waypoint] += 1
	}
	fmt.Println("Total distance travelled: ", distance)

	max_distance := 0
	prev_waypoint := 0
	for i := 0; i < 6; i++{
		index := (6-i)%6
		count := waypoint_count[index]
		if count == 0 {
			continue
		}
		max_distance += 6 * count - (prev_waypoint - index + 6)%6
		prev_waypoint = index
	}

	fmt.Println("Maximum distance traversable: ", max_distance)
}
