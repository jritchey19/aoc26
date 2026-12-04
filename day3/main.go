package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func IsSquare(char, x1, x2, y1, y2 string) bool {
	if x1 == char &&
	x2 == char &&
	y1 == char &&
	y2 == char {
		return true
	}

	return false
}

func main() {
	input := flag.String("f","","file to find squares")
	squareChar := flag.String("c","#","character to use for square points")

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

	counter := 0
	height := len(grid)
	width := len(grid[0])

	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			for s := 1; r+s < height && c+s < width; s++ {
				if IsSquare(
					*squareChar,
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
	fmt.Printf("Found %v squares\n",counter)
}
