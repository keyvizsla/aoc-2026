package main

import (
	"fmt"
	"strconv"
)

type ValueCounter struct {
	value int
	count int
}

func solve(inputLines []string) string {
	var countMap map[int]int
	countMap = make(map[int]int)
	for _, val := range inputLines {
		parsedVal, _ := strconv.Atoi(val)
		countMap[parsedVal] = countMap[parsedVal] + 1
	}
	highestValues := []ValueCounter{{-1, -1}, {-1, -1}, {-1, -1}}
	lowestValues := []ValueCounter{{-1, len(inputLines) + 1}, {-1, len(inputLines) + 1}, {-1, len(inputLines) + 1}}
	for value, count := range countMap {
		updateMostCommonVals(highestValues, ValueCounter{value, count})
		updateLeastCommonVals(lowestValues, ValueCounter{value, count})
	}
	solutionHighest := highestValues[0].value * highestValues[1].value * highestValues[2].value
	solutionLowest := lowestValues[0].value * lowestValues[1].value * lowestValues[2].value
	return fmt.Sprintf("Product of most common keys: %d\nProduct of least common keys: %d", solutionHighest, solutionLowest)
}

// Given the most common counts and the incoming new count, update the most common counts in place.
func updateMostCommonVals(highest []ValueCounter, incoming ValueCounter) {
	for i, counter := range highest {
		if incoming.count >= counter.count {
			temp := highest[i]
			highest[i] = incoming
			incoming = temp
		}
	}
}

// Given the most common counts and the incoming new count, update the most common counts in place.
func updateLeastCommonVals(lowest []ValueCounter, incoming ValueCounter) {
	for i, counter := range lowest {
		if incoming.count <= counter.count {
			temp := lowest[i]
			lowest[i] = incoming
			incoming = temp
		}
	}
}
