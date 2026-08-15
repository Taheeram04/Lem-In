# lem-in

A digital ant farm. Give `lem-in` a file describing a colony (rooms, tunnels,
and a number of ants), and it works out the fastest way to march every ant
from `##start` to `##end`, then prints the file back followed by every move
each ant makes, turn by turn.

```
go build -o lem-in .
./lem-in examples/example00.txt
```

## How it works

1. **Parse** (`farm/parser.go`) — reads the file line by line. Blank lines
   and `#comments` are skipped. `##start` / `##end` mark the *next* room
   line as the start/end room. Everything else is either a room
   (`name x y`) or a tunnel (`name1-name2`). Anything that isn't one of
   those and isn't a comment/marker is an unrecognized command and is
   ignored, per the spec. Any structural problem (bad ant count, missing
   start/end, duplicate rooms, links to unknown rooms, bad coordinates,
   room names starting with `L`/`#`, self-links, duplicate links, etc.)
   produces `ERROR: invalid data format, <reason>`.

2. **Find disjoint paths** (`farm/pathfinder.go`) — repeatedly runs a
   breadth-first search for the shortest remaining path from `##start` to
   `##end`. After each path is found, every intermediate room it uses is
   marked "blocked" so later searches can't reuse it. Because
   `##start`/`##end` can hold any number of ants but every other room can
   hold only one, this produces a set of vertex-disjoint paths that ants
   can walk down simultaneously with zero risk of collision — and since
   BFS always returns the shortest available path, shorter paths are
   found (and preferred) first.

3. **Assign ants & simulate** (`farm/simulator.go`) — ants are hard to
   distribute optimally by hand once path lengths differ, so this uses a
   simple greedy rule: send each ant, one at a time, down whichever
   currently-available path would let it finish soonest (current ants
   already on that path + that path's length). This is optimal because
   ants enter a path at a constant rate of one per turn, so the k-th ant
   sent down a path with `s` steps always finishes on turn `k + s`.
   From there, generating the turn-by-turn moves is direct arithmetic —
   no room is ever entered by more than one ant on the same turn, because
   the paths never share a room in the first place.

4. **Print** (`main.go`) — echoes the original file content, a blank
   line, then one line per turn listing every ant that moved, e.g.
   `L1-4 L2-5`.

## Error handling

`lem-in` never panics or exits abnormally. All parsing/validation failures
and an unrecoverable-panic safety net funnel into a single
`ERROR: invalid data format[, reason]` message on stdout, with exit code 1.
Handled cases include: missing/invalid ant count, missing `##start` or
`##end`, duplicate rooms or links, links to undeclared rooms, self-links,
malformed room coordinates, room names starting with `L` or `#`, and
colonies with no path at all between start and end.

## Testing

```
go test ./...
```

Unit tests cover the parser (valid files + every error case), the
path-finder (single/multiple/disjoint paths, and that cycles in the graph
don't cause an infinite loop), and the simulator (correct turn count,
every ant arrives, no two ants ever enter the same room on the same turn).

`examples/` contains a handful of sample maps, including the one from the
project subject (`example00.txt`), a map with multiple paths of different
lengths (`example01.txt`), and a larger stress map (`stress.txt`, 300+
rooms) to sanity-check performance.

## Project layout

```
lem-in/
├── main.go                  # CLI entry point
├── farm/
│   ├── types.go              # Room / Colony data structures
│   ├── errors.go              # ERROR: invalid data format helpers
│   ├── parser.go              # file -> Colony
│   ├── pathfinder.go          # Colony -> disjoint shortest paths
│   ├── simulator.go           # paths -> turn-by-turn ant moves
│   ├── parser_test.go
│   ├── pathfinder_test.go
│   └── simulator_test.go
└── examples/                  # sample colony files
```

Only the Go standard library is used (`bufio`, `sort`, `strconv`,
`strings`, `errors`, `fmt`, `os`).
