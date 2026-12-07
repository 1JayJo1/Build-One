package graph

import "github.com/1JayJo1/Build-One/internal/config"

type Graph struct {
	Adjacency map[string][]string
	InDegree  map[string]int
	Nodes     []string
}

func Build(tasks []config.Task) (*Graph, error) {
	g := &Graph{
		Adjacency: make(map[string][]string),
		InDegree:  make(map[string]int),
		Nodes:     make([]string, 0, len(tasks)),
	}

	// Step 1: Register all nodes.
	for _, task := range tasks {
		g.Nodes = append(g.Nodes, task.Name)
		g.Adjacency[task.Name] = []string{}
		g.InDegree[task.Name] = 0
	}

	// Step 2: Construct dependency edges.
	for _, task := range tasks {
		for _, dependency := range task.DependsOn {
			g.Adjacency[dependency] = append(
				g.Adjacency[dependency],
				task.Name,
			)

			g.InDegree[task.Name]++
		}
	}

	return g, nil
}
