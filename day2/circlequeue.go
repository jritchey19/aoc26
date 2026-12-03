package main

import (
	"fmt"
	"slices"
)

type Node struct {
	Prev       *Node
	Next       *Node
	Color      string
}

type CircleQueue struct {
	Current      *Node
	Distance     int64
	Start        *Node
	Waypoints    []string
}

func NewCircleQueue(waypoints []string, current string) *CircleQueue {
	cq := CircleQueue{}
	var nodes []*Node
	match := 0

	for i, v := range waypoints {
		nodes = append(nodes, &Node{Color: v})
		cq.Waypoints = append(cq.Waypoints, v)
		if v == current {
			match = i
		}
	}

	for i := range nodes {
		if i == 0 {
			nodes[i].Prev = nodes[len(nodes)-1]
			nodes[i].Next = nodes[i + 1]
		} else if i == len(nodes) - 1 {
			nodes[i].Prev = nodes[i - 1]
			nodes[i].Next = nodes[0]
		} else {
			nodes[i].Prev = nodes[i - 1]
			nodes[i].Next = nodes[i + 1]
		}
	}

	cq.Current = nodes[match]
	cq.Distance = 0
	cq.Start = nodes[match]

	return &cq
}

func (cq *CircleQueue) Reset() {
	cq.Current = cq.Start
	cq.Distance = 0
}

func (cq *CircleQueue) MoveForward(c string) {
	for {
		cq.Distance++
		cq.Current = cq.Current.Next

		if cq.Current.Color == c {
			break
		}
	}
}

func (cq *CircleQueue) MoveBackwards(c string) {
	for {
		cq.Distance++
		cq.Current = cq.Current.Prev

		if cq.Current.Color == c {
			break
		}
	}
}

func (cq *CircleQueue) Move(pattern string, backwards bool) (int64, error) {
	cq.Reset()

	for _,c := range pattern {
		if !slices.Contains(cq.Waypoints, string(c)) {
			unknownWaypointsErr := fmt.Errorf("move: pattern contains unknown waypoint")
			return 0, unknownWaypointsErr
		}

		if backwards {
			cq.MoveBackwards(string(c))
		} else {
			cq.MoveForward(string(c))
		}
	}

	return cq.Distance, nil
}

func (cq *CircleQueue) Find(pattern string) map[string]int {
	match := make(map[string]int)
	for _,w := range cq.Waypoints {
		for _,c := range pattern {
			if string(c) == w {
				match[string(c)]++
			}
		}
	}

	return match
}

func (cq *CircleQueue) DistanceTo(target string, backwards bool) int64 {
	counter := int64(0)
	start := cq.Current
	for {
		if backwards {
			start = start.Prev
		} else {
			start = start.Next
		}
		counter++
		if start.Color == target {
			break
		}
	}

	return counter
}

func (cq *CircleQueue) Longest(pattern string, backwards bool) (int64, error) {
	cq.Reset()
	colorCount := cq.Find(pattern)

	for {
		bestColor := ""
		bestDistance := int64(-1)
		for color := range colorCount {
			d := cq.DistanceTo(color, backwards)
			if d > bestDistance {
				bestColor = color
				bestDistance = d
			}
		}

		if backwards {
			cq.MoveBackwards(bestColor)
		} else {
			cq.MoveForward(bestColor)
		}

		if colorCount[bestColor] > 0 {
			colorCount[bestColor]--
		} 

		if colorCount[bestColor] == 0 {
			delete(colorCount, bestColor)
		}

		if len(colorCount) == 0 {
			break
		}
	}

	return cq.Distance, nil
}
