package main

import (
	"fmt"
	"strings"
)

// assignAnts decides which path each ant takes.
// Each ant goes on the path where it would arrive the earliest:
// arrival = path length + ants already on that path.
func assignAnts(ants int, paths [][]string) []int {
	onPath := make([]int, len(paths))
	choice := make([]int, ants)
	for a := 0; a < ants; a++ {
		best := 0
		for p := 1; p < len(paths); p++ {
			if len(paths[p])+onPath[p] <= len(paths[best])+onPath[best] {
				best = p
			}
		}
		choice[a] = best
		onPath[best]++
	}
	return choice
}

// countTurns returns how many turns all ants need on these paths.
func countTurns(ants int, paths [][]string) int {
	if len(paths) == 0 {
		return -1
	}
	choice := assignAnts(ants, paths)
	onPath := make([]int, len(paths))
	for _, p := range choice {
		onPath[p]++
	}
	turns := 0
	for p, count := range onPath {
		if count > 0 {
			t := len(paths[p]) + count - 1 // our formula!
			if t > turns {
				turns = t
			}
		}
	}
	return turns
}

// Simulate produces one output line per turn, like "L1-2 L2-3".
func Simulate(ants int, paths [][]string) []string {
	choice := assignAnts(ants, paths)

	// startTurn[a]: the turn ant a leaves start.
	startTurn := make([]int, ants)
	sent := make([]int, len(paths))
	for a := 0; a < ants; a++ {
		p := choice[a]
		startTurn[a] = sent[p] + 1
		sent[p]++
	}

	total := countTurns(ants, paths)
	var lines []string
	for turn := 1; turn <= total; turn++ {
		var moves []string
		for a := 0; a < ants; a++ {
			step := turn - startTurn[a] // index in its path
			path := paths[choice[a]]
			if step >= 0 && step < len(path) {
				moves = append(moves, fmt.Sprintf("L%d-%s", a+1, path[step]))
			}
		}
		lines = append(lines, strings.Join(moves, " "))
	}
	return lines
}
