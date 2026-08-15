package farm

func bfsShortestPath(c *Colony, blocked map[string]bool) []string {
	prev := make(map[string]string)
	visited := map[string]bool{c.Start: true}
	queue := []string{c.Start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == c.End {
			return reconstructPath(prev, c.Start, c.End)
		}

		for _, next := range c.Neighbors(cur) {
			if visited[next] {
				continue
			}
			if blocked[next] && next != c.End {
				continue
			}
			visited[next] = true
			prev[next] = cur
			queue = append(queue, next)
		}
	}
	return nil
}

func reconstructPath(prev map[string]string, start, end string) []string {
	path := []string{end}
	for path[len(path)-1] != start {
		path = append(path, prev[path[len(path)-1]])
	}
	// reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}


func FindDisjointPaths(c *Colony) [][]string {
	blocked := make(map[string]bool)
	var paths [][]string

	for {
		path := bfsShortestPath(c, blocked)
		if path == nil {
			break
		}
		// Block every intermediate room (not start, not end) so future
		// searches cannot reuse it.
		for _, room := range path {
			if room != c.Start && room != c.End {
				blocked[room] = true
			}
		}
		paths = append(paths, path)
	}
	return paths
}
