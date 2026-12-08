package main

import (
	"fmt"
)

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

func main() {
	r1, c1, r2, c2, r3, c3 := OtherCorners(0, 0, 0, 4)
  fmt.Println(r1, c1, r2, c2, r3, c3)
}
