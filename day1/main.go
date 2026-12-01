package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type NumCount struct {
	numbers map[int64]int64
}

func NewNumCount() *NumCount {
	return &NumCount {
		numbers: make(map[int64]int64),
	}
}

func (n *NumCount) Add(i int64) {
	n.numbers[i]++
}

func (n *NumCount) KeysByCount(descending bool) []int64 {
	keys := make([]int64, 0, len(n.numbers))
	
	// Add the keys to a slice
	for k := range n.numbers {
		keys = append(keys, k)
	}

	// sort the slices by checking if i is larger than j
	sort.Slice(keys, func(i, j int) bool {
		if descending {
			return n.numbers[keys[i]] > n.numbers[keys[j]]
		}
		return n.numbers[keys[i]] < n.numbers[keys[j]]
	})

	return keys
}

func main() {
	least := flag.Bool("l", false, "Sort by least count (least common)")
	flag.Parse()

	args := flag.Args()

	if len(args) != 1 {
		log.Fatal("usage: program [-l] input.txt")
	}

	file, err := os.Open(args[0])
	if err != nil {
		openErr := fmt.Errorf("failed to open: %w", err)
		log.Fatal(openErr)
	}
	defer file.Close()

	nc := NewNumCount()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		word := scanner.Text()
		if num, err := strconv.ParseInt(word, 10, 64); err == nil {
			nc.Add(num)
		}
	}

	if err := scanner.Err(); err != nil {
		scannerErr := fmt.Errorf("scanner: %w", err)
		log.Fatal(scannerErr)
	}

	sortedKeys := nc.KeysByCount(!*least)
	firstThree := sortedKeys[:3]

	firstAnswer := int64(1)
	for _, i := range firstThree {
		firstAnswer = firstAnswer * i
	}

	fmt.Printf("Answer: %v\n", firstAnswer)
	
}
