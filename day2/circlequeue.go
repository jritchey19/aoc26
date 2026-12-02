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
	cq.Current = cq.Start
	cq.Distance = 0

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
