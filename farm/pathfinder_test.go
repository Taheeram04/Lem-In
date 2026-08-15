package farm

import "testing"

func buildColony(t *testing.T, rooms []string, start, end string, links [][2]string) *Colony {
	t.Helper()
	c := newColony()
	for _, name := range rooms {
		if !c.addRoom(&Room{Name: name}) {
			t.Fatalf("failed to add room %q", name)
		}
	}
	c.Start = start
	c.End = end
	for _, l := range links {
		if !c.addLink(l[0], l[1]) {
			t.Fatalf("failed to add link %v", l)
		}
	}
	return c
}

func TestNoPathReturnsEmpty(t *testing.T) {
	c := buildColony(t, []string{"start", "a", "end"}, "start", "end", [][2]string{{"start", "a"}})
	paths := FindDisjointPaths(c)
	if len(paths) != 0 {
		t.Fatalf("expected no paths, got %v", paths)
	}
}

func TestSinglePath(t *testing.T) {
	c := buildColony(t, []string{"start", "a", "end"}, "start", "end",
		[][2]string{{"start", "a"}, {"a", "end"}})
	paths := FindDisjointPaths(c)
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(paths))
	}
	if len(paths[0]) != 3 {
		t.Fatalf("expected path of 3 rooms, got %v", paths[0])
	}
}

func TestMultipleDisjointPaths(t *testing.T) {
	// start -- a -- end
	// start -- b -- end
	c := buildColony(t, []string{"start", "a", "b", "end"}, "start", "end",
		[][2]string{{"start", "a"}, {"a", "end"}, {"start", "b"}, {"b", "end"}})
	paths := FindDisjointPaths(c)
	if len(paths) != 2 {
		t.Fatalf("expected 2 disjoint paths, got %d: %v", len(paths), paths)
	}
}

func TestCycleDoesNotHang(t *testing.T) {
	c := buildColony(t, []string{"start", "a", "b", "c", "end"}, "start", "end",
		[][2]string{{"start", "a"}, {"a", "b"}, {"b", "c"}, {"c", "a"}, {"c", "end"}})
	paths := FindDisjointPaths(c)
	if len(paths) == 0 {
		t.Fatalf("expected at least one path")
	}
}

func TestPathsAreVertexDisjoint(t *testing.T) {
	c := buildColony(t, []string{"start", "a", "b", "c", "end"}, "start", "end",
		[][2]string{
			{"start", "a"}, {"a", "end"},
			{"start", "b"}, {"b", "c"}, {"c", "end"},
		})
	paths := FindDisjointPaths(c)
	seen := map[string]bool{}
	for _, p := range paths {
		for _, room := range p {
			if room == c.Start || room == c.End {
				continue
			}
			if seen[room] {
				t.Fatalf("room %q reused across paths: %v", room, paths)
			}
			seen[room] = true
		}
	}
}
