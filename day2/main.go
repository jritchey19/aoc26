package main

import (
	"fmt"
	"log"
)

func main() {
	waypoints := []string{"r","o","y","g","b","v"}
	cq := NewCircleQueue(waypoints, "r")
	patterns := []string{"roygbv","vvvvvv","obbvb"}

	for _,p := range patterns {
		results, err := cq.Move(p,false)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Distance gone for %v: %v\n", p, results)
	}
}
