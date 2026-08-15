package farm

import (
	"strings"
	"testing"
)

func TestParseValidFile(t *testing.T) {
	input := `3
##start
0 0 3
1 2 5
##end
2 8 3
0-1
1-2
`
	c, lines, err := ParseFile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.AntCount != 3 {
		t.Errorf("AntCount = %d, want 3", c.AntCount)
	}
	if c.Start != "0" || c.End != "2" {
		t.Errorf("Start/End = %q/%q, want 0/2", c.Start, c.End)
	}
	if len(c.Rooms) != 3 {
		t.Errorf("len(Rooms) = %d, want 3", len(c.Rooms))
	}
	if len(lines) != 8 {
		t.Errorf("len(lines) = %d, want 8", len(lines))
	}
}

func TestParseIgnoresComments(t *testing.T) {
	input := `2
#a plain comment
##start
0 0 0
##end
1 1 1
#another comment
0-1
`
	c, _, err := ParseFile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.Rooms) != 2 {
		t.Errorf("len(Rooms) = %d, want 2", len(c.Rooms))
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"no ants":           "##start\n0 0 0\n##end\n1 1 1\n0-1\n",
		"zero ants":         "0\n##start\n0 0 0\n##end\n1 1 1\n0-1\n",
		"negative ants":     "-2\n##start\n0 0 0\n##end\n1 1 1\n0-1\n",
		"no start":          "1\n0 0 0\n##end\n1 1 1\n0-1\n",
		"no end":            "1\n##start\n0 0 0\n1 1 1\n0-1\n",
		"start equals end":  "1\n##start\n##end\n0 0 0\n",
		"duplicate room":    "1\n##start\n0 0 0\n##end\n1 1 1\n0 2 2\n0-1\n",
		"unknown room link": "1\n##start\n0 0 0\n##end\n1 1 1\n0-9\n",
		"self link":         "1\n##start\n0 0 0\n##end\n1 1 1\n0-0\n",
		"duplicate link":    "1\n##start\n0 0 0\n##end\n1 1 1\n0-1\n0-1\n",
		"room name L":       "1\n##start\nL0 0 0\n##end\n1 1 1\n",
		"bad coordinates":   "1\n##start\n0 x 0\n##end\n1 1 1\n0-1\n",
		"no rooms at all":   "1\n",
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := ParseFile(strings.NewReader(input))
			if err == nil {
				t.Errorf("expected error for case %q, got nil", name)
			}
		})
	}
}
