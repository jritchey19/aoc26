package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	reverse := flag.Bool("r", false, "Reverse the waypoints walk")
	start := flag.String("s","r","Starting waypoint")
	defaultWaypoints := []string{"r","o","y","g","b","v"}
	var waypoints []string
	flag.Func("w","List of waypoints [single char comma seperated]", func(s string) error {
		for _,c := range strings.Split(s, ",") {
			waypoints = append(waypoints, c)
		}
		return nil
	})

	flag.Parse()

	if len(waypoints) == 0 {
		waypoints = defaultWaypoints
	}

	args := flag.Args()

	if len(args) != 1 {
		log.Fatal("usage: program [-r, -w] input.txt")
	}

	file,err := os.Open(args[0])
	if err != nil {
		openErr := fmt.Errorf("failed to open: %w", err)
		log.Fatal(openErr)
	}
	defer file.Close()

	cq := NewCircleQueue(waypoints, *start)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	var patterns []string
	for scanner.Scan() {
		word := scanner.Text()
		patterns = append(patterns, word)
	}

	for _,p := range patterns {
		results, err := cq.Move(p,*reverse)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Distance gone for %v: %v\n", p, results)
	}
}
