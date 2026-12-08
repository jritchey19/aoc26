package main

import (
	"fmt"
	"log"
)

type Point [2]int

func canonical(p1, p2, p3, p4 Point) [4]Point {
    pts := [4]Point{p1, p2, p3, p4}
    // sort by row, then by column
    sort.Slice(pts[:], func(i, j int) bool {
        if pts[i][0] != pts[j][0] {
            return pts[i][0] < pts[j][0]
        }
        return pts[i][1] < pts[j][1]
    })
    return pts
}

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

func RotationSearch(grid []string, char string) int {
	height := len(grid)
	width := len(grid[0])
	seen := make(map[[4][2]int]struct{})

	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			if grid[r][c] != char {
				continue
			}

			for dx := -height; dx < height; dx++ {
				for dy := -width; dy < width; dy++ {
					if dx == 0 && dy == 0 {
						continue
					}

					r1, c1, r2, c2, r3, c3 := OtherCorners(r, c, dx, dy)
					if !onGrid(r1, c1, height, width) || !onGrid(r2, c2, height, width) {
						continue
					}

					if grid[r1][c1] == char && grid[r2][c2] == char && grid[r3][c3] == char {

					}
				}
			}
		}
	}

	return len(seen)
}
