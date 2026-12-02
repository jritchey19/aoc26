package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math/big"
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
		ci, cj := n.numbers[keys[i]], n.numbers[keys[j]]
		if ci != cj {
			if descending {
				return ci > cj
			}

			return ci < cj
		}

		return keys[i] < keys[j]
	})

	return keys
}

func (n *NumCount) MultiplyByN(i int64, descending bool) *big.Int {
	keys := n.KeysByCount(descending)

	limit := min(int(i), len(keys))

	product := big.NewInt(1)
	for _, k := range keys[:limit] {
		product.Mul(product, big.NewInt(k))
	}

	return product
}

func main() {
	least := flag.Bool("l", false, "Sort by least count (least common)")
	nMult := flag.Int64("n", 3, "n keys multiplied")
	flag.Parse()

	args := flag.Args()

	if len(args) != 1 {
		log.Fatal("usage: program [-l, -n] input.txt")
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

	answer := nc.MultiplyByN(*nMult,!*least)

	fmt.Printf("Answer: %v\n", answer)
	
}
