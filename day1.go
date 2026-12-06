package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func day1() {
	f, err := os.ReadFile("day1.txt")
	if err != nil {
		log.Fatal("could not open file")
	}

	countMap := make(map[int]int)
	for _, n := range strings.Split(string(f), "\n") {
		if n == "" {
			continue
		}
		k, err := strconv.Atoi(n)
		if err != nil {
			log.Fatal("cannot convert value to int")
		}
		if _, ok := countMap[k]; ok {
			countMap[k] = countMap[k] + 1
		} else {
			countMap[k] = 1
		}
	}

	var highKeys [][2]int
	var lowKeys [][2]int
	var keysArr [][2]int
	for k, v := range countMap {
		if v > 1 {
			highKeys = append(highKeys, [2]int{k, v})
		} else {
			lowKeys = append(lowKeys, [2]int{k, v})
		}
		keysArr = append(keysArr, [2]int{k, v})
	}
	slices.SortFunc(keysArr, func(a, b [2]int) int {
		return b[1] - a[1]
	})

	fmt.Println("part 1")
	fmt.Println(keysArr[0][0] * keysArr[1][0] * keysArr[2][0])
	fmt.Println("part 2")
	fmt.Println(keysArr[len(keysArr)-1][0] * keysArr[len(keysArr)-2][0] * keysArr[len(keysArr)-3][0])
}
