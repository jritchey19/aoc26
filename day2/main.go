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
	// Setup flags for commandline
	reverse := flag.Bool("r", false, "reverse the waypoints walk")
	start := flag.String("s","r","starting waypoint")
	input := flag.String("f","","input file")
	pattern := flag.String("p","","given pattern to use instead of file.")
	longest := flag.Bool("l",false,"find the longest path with given input")

	// Default Waypoints for the program to use if no waypoints given
	defaultWaypoints := []string{"r","o","y","g","b","v"}

	// Flag function to define waypoints in flag `w`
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

	if len(*input) == 0 && len(*pattern) == 0 {
		log.Fatal("need either file or pattern flag: usage: program [-r, -w, -f input.txt, -p roybvory]")
	}

	if len(*input) > 0 && len(*pattern) > 0 {
		log.Fatal("both input and pattern flags given, its either or: usage: program [-r, -w, -f input.txt, -p roybvory]")
	}

	var patterns []string
	cq := NewCircleQueue(waypoints, *start)

	if len(*input) > 0 {
		file,err := os.Open(*input)
		if err != nil {
			openErr := fmt.Errorf("failed to open: %w", err)
			log.Fatal(openErr)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		scanner.Split(bufio.ScanWords)

		for scanner.Scan() {
			word := scanner.Text()
			patterns = append(patterns, word)
		}
	} else {
		patterns = append(patterns, *pattern)
	} 


	for _,p := range patterns {
		if *longest {
			results, err := cq.Longest(p,*reverse)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Farthest Distance gone for %v: %v\n", p, results)
		} else {
			results, err := cq.Move(p,*reverse)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Distance gone for %v: %v\n", p, results)
		}

	}
}
