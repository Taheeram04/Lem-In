// Package farm implements the parsing, path-finding and simulation logic
// for the lem-in ant farm problem.
package farm

import "sort"

// Room represents a single room in the colony, identified by a unique
// name and a pair of coordinates.
type Room struct {
	Name string
	X, Y int
}

// Colony holds the full description of an ant farm: how many ants need
// to cross, every room, and how the rooms are linked together.
type Colony struct {
	AntCount int

	Start string
	End   string

	RoomOrder []string         // room names in the order they were declared
	Rooms     map[string]*Room // name -> room

	LinkOrder [][2]string // links in the order they were declared
	adjacency map[string]map[string]bool
}

// newColony creates an empty, initialized Colony.
func newColony() *Colony {
	return &Colony{
		Rooms:     make(map[string]*Room),
		adjacency: make(map[string]map[string]bool),
	}
}

// addRoom registers a new room. It returns false if a room with the same
// name already exists.
func (c *Colony) addRoom(r *Room) bool {
	if _, exists := c.Rooms[r.Name]; exists {
		return false
	}
	c.Rooms[r.Name] = r
	c.RoomOrder = append(c.RoomOrder, r.Name)
	c.adjacency[r.Name] = make(map[string]bool)
	return true
}

// addLink connects two existing rooms. It returns false if either room is
// unknown, if the link already exists, or if it is a self-link.
func (c *Colony) addLink(a, b string) bool {
	if a == b {
		return false
	}
	if _, ok := c.Rooms[a]; !ok {
		return false
	}
	if _, ok := c.Rooms[b]; !ok {
		return false
	}
	if c.adjacency[a][b] {
		return false // duplicate tunnel
	}
	c.adjacency[a][b] = true
	c.adjacency[b][a] = true
	c.LinkOrder = append(c.LinkOrder, [2]string{a, b})
	return true
}

// Neighbors returns the names of the rooms directly linked to room, in a
// deterministic (sorted) order so that path-finding results are stable
// and reproducible across runs.
func (c *Colony) Neighbors(room string) []string {
	neigh := make([]string, 0, len(c.adjacency[room]))
	for n := range c.adjacency[room] {
		neigh = append(neigh, n)
	}
	sort.Strings(neigh)
	return neigh
}
