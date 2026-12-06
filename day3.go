package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func getMap() []byte {
	mapFile, err := os.ReadFile("day3.txt")
	if err != nil {
		log.Fatal("could not read map file")
	}
	return mapFile
}

func mapConv(mapFile []byte) (mapSlices [][]string) {
	mapFileS := string(mapFile)

	for line := range strings.Lines(mapFileS) {
		if line == "" {
			continue
		}
		lineSlice := strings.Split(line, "")
		mapSlices = append(mapSlices, lineSlice)
	}

	return
}

func isTree(c string) bool {
	return c == "#"
}

func main() {
	mapFile := getMap()
	mapSlices := mapConv(mapFile)
	maxRows := len(mapSlices) - 1
	squares := 0

	for i, s := range mapSlices {
		baseTreeIndex := -1
		for j, c := range s {
			if isTree(c) {
				baseTreeIndex = j

				for k, c2 := range s[baseTreeIndex+1:] {
					if isTree(c2) {
						realIndex := k + 1 + j
						if realIndex >= len(s) {
							continue
						}
						distance := realIndex - baseTreeIndex
						searchRow := distance + i
						if searchRow > maxRows { // not possible to build square
							break
						}

						if mapSlices[searchRow][baseTreeIndex] == "#" && mapSlices[searchRow][realIndex] == "#" {
							fmt.Printf("top row: %v, first tree: %v, second tree: %v, bottom row: %v\n", i, baseTreeIndex, realIndex, searchRow)
							squares++
						}

					}
				}
			}
		}
	}
	fmt.Println(squares)

}
