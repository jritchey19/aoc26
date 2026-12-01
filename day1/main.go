package main

import (
	"bufio"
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

func (n *NumCount) KeysByCount() []int64 {
	keys := make([]int64, 0, len(n.numbers))
	for k := range n.numbers {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return n.numbers[keys[i]] > n.numbers[keys[j]]
	})

	return keys
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		log.Fatal("missing input file.")
	}

	if len(args) > 1 {
		log.Fatal("gave more than one arg, give input file.")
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

	sortedKeys := nc.KeysByCount()
	for _, k := range sortedKeys {
		fmt.Printf("Number: %v | Count: %v\n",k,nc.numbers[k])
	}
}
