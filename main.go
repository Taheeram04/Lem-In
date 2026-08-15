// Command lem-in reads a description of an ant colony from a file and
// prints the fastest way to march every ant from ##start to ##end.
package main

import (
	"bufio"
	"fmt"
	"os"

	"lem-in/farm"
)

func main() {
	// Never let an unexpected panic crash the program in a way that looks
	// like a crash rather than a handled error.
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("ERROR: invalid data format")
			os.Exit(1)
		}
	}()

	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid data format, usage: lem-in <file>")
		os.Exit(1)
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: invalid data format, cannot read file")
		os.Exit(1)
	}
	defer f.Close()

	colony, rawLines, err := farm.ParseFile(f)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	paths := farm.FindDisjointPaths(colony)
	if len(paths) == 0 {
		fmt.Println("ERROR: invalid data format, no path found between " + colony.Start + " and " + colony.End)
		os.Exit(1)
	}

	sim := farm.Simulate(colony, paths)

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for _, line := range rawLines {
		fmt.Fprintln(out, line)
	}
	fmt.Fprintln(out)

	for _, moves := range sim.Turns {
		first := true
		for _, m := range moves {
			if !first {
				fmt.Fprint(out, " ")
			}
			fmt.Fprintf(out, "L%d-%s", m.Ant, m.Room)
			first = false
		}
		fmt.Fprintln(out)
	}
}
