# lem-in

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![Algorithms](https://img.shields.io/badge/Algorithms-max--flow-6f42c1)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A digital ant farm written in Go. The program reads a colony of rooms and tunnels, then moves all the ants from `##start` to `##end` in the **fewest possible turns**.

## Usage

```bash
go run . <file.txt>
```

An example file is in `examples/`.

### Input format

```
3            number of ants
##start
A 0 0        room name, x, y
B 1 1
C 1 -1
##end
D 2 0
A-B          tunnel between two rooms
A-C
B-D
C-D
```

### Output

The program prints the input, a blank line, then one line per turn. `L<ant>-<room>` means that ant moved into that room.

```
L1-C L2-B
L1-D L2-D L3-C
L3-D
```

Each room (except start and end) can hold one ant at a time, and each tunnel can be used once per turn.

Bad input (no ants, missing start or end, unknown rooms, duplicate rooms, no path) prints `ERROR: invalid data format`, with a short reason when there is one.

## How it works

Finding the shortest path is not enough: with many ants, several paths that don't share rooms are usually faster. The program finds the best set of these paths with a **max-flow** algorithm:

1. **Node splitting.** Each room becomes two nodes (`in` and `out`) joined by an edge of capacity 1, so only one path can go through a room.
2. **Edmonds-Karp.** BFS runs again and again on the residual graph. Each run adds one more path and can re-route earlier paths if that frees space.
3. **Pick the best set.** After each new path, the program works out how many turns the ants would need, and keeps the set with the fewest turns.
4. **Send the ants.** Each ant goes on the path where it would arrive first (path length plus ants already waiting on it), then the moves are printed turn by turn.

## Project structure

```
lem-in/
├── main.go         reads the file and runs the steps
├── parser.go       reads and validates the colony
├── paths.go        max-flow search for the best paths
├── simulate.go     assigns ants and builds the turns
└── examples/       sample input
```

## Authors

- **Naser Alrayes** (nalrayes)
- **Khalid Albuainain** (kalbuain)

Built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.
