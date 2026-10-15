package main

// This file finds the best set of non-overlapping (disjoint) paths.
//
// Idea (Edmonds-Karp max-flow with "node splitting"):
//   - Every room R becomes two nodes: R_in and R_out, joined by an edge
//     of capacity 1. That makes sure only ONE path can pass through a room.
//   - Every tunnel A-B becomes A_out -> B_in and B_out -> A_in.
//   - We run BFS again and again. Each BFS adds one more path, and is
//     allowed to "re-route" earlier paths if that frees space.
//   - After each new path, we calculate how many turns the ants would need.
//     We keep the set of paths that gives the fewest turns.

type edge struct {
	to, rev, cap int
}

type flowGraph struct {
	adj [][]edge
}

func (g *flowGraph) addEdge(u, v, capacity int) {
	g.adj[u] = append(g.adj[u], edge{v, len(g.adj[v]), capacity})
	g.adj[v] = append(g.adj[v], edge{u, len(g.adj[u]) - 1, 0})
}

// FindBestPaths returns the paths (room names, without start, ending at end).
func FindBestPaths(c *Colony) [][]string {
	// Give every room a number.
	names := []string{}
	id := map[string]int{}
	for _, name := range c.Order {
		id[name] = len(names)
		names = append(names, name)
	}
	n := len(names)
	in := func(r int) int { return 2 * r }
	out := func(r int) int { return 2*r + 1 }

	g := &flowGraph{adj: make([][]edge, 2*n)}
	for r := 0; r < n; r++ {
		capacity := 1
		if names[r] == c.Start || names[r] == c.End {
			capacity = c.Ants // start/end can hold many ants
		}
		g.addEdge(in(r), out(r), capacity)
	}
	// Add links in file order so results are always the same.
	for _, pr := range c.Pairs {
		a, b := id[pr[0]], id[pr[1]]
		g.addEdge(out(a), in(b), 1)
		g.addEdge(out(b), in(a), 1)
	}

	source, sink := out(id[c.Start]), in(id[c.End])

	var best [][]string
	bestTurns := -1

	for found := 0; found < c.Ants; found++ {
		if !augment(g, source, sink) {
			break // no more paths
		}
		paths := extractPaths(g, source, sink, names)
		turns := countTurns(c.Ants, paths)
		if bestTurns == -1 || turns < bestTurns {
			best, bestTurns = paths, turns
		}
	}
	return best
}

// augment runs one BFS on the residual graph and pushes one unit of flow.
func augment(g *flowGraph, s, t int) bool {
	parent := make([][2]int, len(g.adj)) // {node, edge index}
	for i := range parent {
		parent[i] = [2]int{-1, -1}
	}
	parent[s] = [2]int{s, -1}
	queue := []int{s}

	for len(queue) > 0 && parent[t][0] == -1 {
		u := queue[0]
		queue = queue[1:]
		for i, e := range g.adj[u] {
			if e.cap > 0 && parent[e.to][0] == -1 {
				parent[e.to] = [2]int{u, i}
				queue = append(queue, e.to)
			}
		}
	}
	if parent[t][0] == -1 {
		return false
	}
	// Walk back from sink and update capacities.
	for v := t; v != s; {
		u, i := parent[v][0], parent[v][1]
		g.adj[u][i].cap--
		g.adj[v][g.adj[u][i].rev].cap++
		v = u
	}
	return true
}

// extractPaths follows the used tunnels from start to end.
func extractPaths(g *flowGraph, s, t int, names []string) [][]string {
	// Copy how much flow each edge carries so we can consume it.
	used := make([][]int, len(g.adj))
	for u := range g.adj {
		used[u] = make([]int, len(g.adj[u]))
		for i, e := range g.adj[u] {
			// Forward edges between different rooms with flow on them.
			if u%2 == 1 && e.to%2 == 0 && e.to/2 != u/2 {
				back := g.adj[e.to][e.rev].cap // flow = capacity of reverse edge
				used[u][i] = back
			}
		}
	}

	var paths [][]string
	for {
		path := []string{}
		u := s
		ok := false
		for steps := 0; steps <= len(g.adj); steps++ {
			moved := false
			for i, e := range g.adj[u] {
				if used[u][i] > 0 {
					used[u][i]--
					room := e.to / 2
					path = append(path, names[room])
					if e.to == t {
						ok = true
					}
					u = 2*room + 1 // jump to that room's "out" node
					moved = true
					break
				}
			}
			if ok || !moved {
				break
			}
		}
		if !ok {
			break
		}
		paths = append(paths, path)
	}

	// Sort shortest first.
	for i := 1; i < len(paths); i++ {
		for j := i; j > 0 && len(paths[j]) < len(paths[j-1]); j-- {
			paths[j], paths[j-1] = paths[j-1], paths[j]
		}
	}
	return paths
}
