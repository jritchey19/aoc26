package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func IsSquare(char, x1, x2, y1, y2 string) bool {
	// Check if the character char is the same as x1, x2, y1, y2
	// if it is, its a square
	if x1 == char &&
	x2 == char &&
	y1 == char &&
	y2 == char {
		return true
	}

	return false
}

func OtherCorners(r, c, dx, dy int) (r1, c1, r2, c2, r3, c3 int) {
	// Take a point (r,c) of a square and steps (dx,dy)
	// and finds the other three points as (r1,c1) (r2,c2) (r3,c3)
	r1 = r + dx
	c1 = c + dy
	r2 = r + dy // Perpendicular sides
	c2 = c - dx // see above.
	r3 = r + dx + dy
	c3 = c + dy + dx

	return
}

func GridSearch(grid []string, char string) int {
	counter := 0
	height := len(grid)
	width := len(grid[0])

	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			for s := 1; r+s < height && c+s < width; s++ {
				if IsSquare(
					char,
					string(grid[r][c]),
					string(grid[r][c+s]),
					string(grid[r+s][c]),
					string(grid[r+s][c+s]),
				) {
					counter++
				}
			}
		}
	}

	return counter
}

func main() {
	input := flag.String("f","","file to find squares")
	squareChar := flag.String("c","#","character to use for square points")
	rotation := flag.Bool("r",false,"check for all possible rotations for squares")

	flag.Parse()
	var grid []string

	file,err := os.Open(*input)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		grid = append(grid,scanner.Text())
	}

	if *rotation {

	} else {
		counter := GridSearch(grid, *squareChar)
	}

	fmt.Printf("Found %v squares\n",counter)
}
