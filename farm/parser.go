package farm

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)


func ParseFile(r io.Reader) (*Colony, []string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var rawLines []string
	colony := newColony()

	antCountSet := false
	pendingStart := false
	pendingEnd := false

	for scanner.Scan() {
		line := scanner.Text()
		rawLines = append(rawLines, line)
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			switch trimmed {
			case "##start":
				if pendingStart || pendingEnd {
					return nil, nil, FormatError("malformed start/end marker")
				}
				if colony.Start != "" {
					return nil, nil, FormatError("duplicate ##start command")
				}
				pendingStart = true
			case "##end":
				if pendingStart || pendingEnd {
					return nil, nil, FormatError("malformed start/end marker")
				}
				if colony.End != "" {
					return nil, nil, FormatError("duplicate ##end command")
				}
				pendingEnd = true
			default:
				// a regular comment, ignored
			}
			continue
		}

		if !antCountSet {
			n, err := strconv.Atoi(trimmed)
			if err != nil || n <= 0 {
				return nil, nil, FormatError("invalid number of Ants")
			}
			colony.AntCount = n
			antCountSet = true
			continue
		}

		fields := strings.Fields(trimmed)

		switch {
		case len(fields) == 3:
			// Candidate room definition: "name x y"
			room, err := parseRoom(fields)
			if err != nil {
				return nil, nil, err
			}
			if !colony.addRoom(room) {
				return nil, nil, FormatError("duplicate room name " + room.Name)
			}
			if pendingStart {
				colony.Start = room.Name
				pendingStart = false
			}
			if pendingEnd {
				colony.End = room.Name
				pendingEnd = false
			}

		case len(fields) == 1 && strings.Contains(fields[0], "-"):
			// Candidate link definition: "name1-name2"
			if pendingStart || pendingEnd {
				return nil, nil, FormatError("start/end room not defined")
			}
			parts := strings.Split(fields[0], "-")
			if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
				return nil, nil, FormatError("invalid link format")
			}
			if !colony.addLink(parts[0], parts[1]) {
				return nil, nil, FormatError("invalid link " + fields[0])
			}

		default:
			if pendingStart || pendingEnd {
				return nil, nil, FormatError("start/end room not defined")
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("ERROR: %w", err)
	}

	if !antCountSet {
		return nil, nil, FormatError("invalid number of Ants")
	}
	if len(colony.Rooms) == 0 {
		return nil, nil, FormatError("no rooms found")
	}
	if colony.Start == "" {
		return nil, nil, FormatError("no start room found")
	}
	if colony.End == "" {
		return nil, nil, FormatError("no end room found")
	}
	if colony.Start == colony.End {
		return nil, nil, FormatError("start and end rooms are the same")
	}

	return colony, rawLines, nil
}


func parseRoom(fields []string) (*Room, error) {
	name := fields[0]
	if name == "" || strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return nil, FormatError("invalid room name " + name)
	}
	x, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, FormatError("invalid coordinates for room " + name)
	}
	y, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, FormatError("invalid coordinates for room " + name)
	}
	return &Room{Name: name, X: x, Y: y}, nil
}
