package graph

import (
	"reflect"
	"testing"

	"github.com/1JayJo1/Build-One/internal/config"
)

func TestBuild(t *testing.T) {
	tests := []struct {
		name      string
		tasks     []config.Task
		adjacency map[string][]string
		inDegree  map[string]int
		nodes     []string
	}{
		{
			name: "single task",
			tasks: []config.Task{
				{Name: "A"},
			},
			adjacency: map[string][]string{
				"A": {},
			},
			inDegree: map[string]int{
				"A": 0,
			},
			nodes: []string{"A"},
		},
		{
			name: "two dependent tasks",
			tasks: []config.Task{
				{Name: "A"},
				{Name: "B", DependsOn: []string{"A"}},
			},
			adjacency: map[string][]string{
				"A": {"B"},
				"B": {},
			},
			inDegree: map[string]int{
				"A": 0,
				"B": 1,
			},
			nodes: []string{"A", "B"},
		},
		{
			name: "multiple dependencies",
			tasks: []config.Task{
				{Name: "A"},
				{Name: "B"},
				{Name: "C", DependsOn: []string{"A", "B"}},
			},
			adjacency: map[string][]string{
				"A": {"C"},
				"B": {"C"},
				"C": {},
			},
			inDegree: map[string]int{
				"A": 0,
				"B": 0,
				"C": 2,
			},
			nodes: []string{"A", "B", "C"},
		},
		{
			name: "independent tasks",
			tasks: []config.Task{
				{Name: "A"},
				{Name: "B"},
				{Name: "C"},
			},
			adjacency: map[string][]string{
				"A": {},
				"B": {},
				"C": {},
			},
			inDegree: map[string]int{
				"A": 0,
				"B": 0,
				"C": 0,
			},
			nodes: []string{"A", "B", "C"},
		},
		{
			name: "complex graph",
			tasks: []config.Task{
				{Name: "A"},
				{Name: "B", DependsOn: []string{"A"}},
				{Name: "C", DependsOn: []string{"A"}},
				{Name: "D", DependsOn: []string{"B", "C"}},
			},
			adjacency: map[string][]string{
				"A": {"B", "C"},
				"B": {"D"},
				"C": {"D"},
				"D": {},
			},
			inDegree: map[string]int{
				"A": 0,
				"B": 1,
				"C": 1,
				"D": 2,
			},
			nodes: []string{"A", "B", "C", "D"},
		},
		{
			name:      "empty graph",
			tasks:     []config.Task{},
			adjacency: map[string][]string{},
			inDegree:  map[string]int{},
			nodes:     []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Build(tt.tasks)

			if err != nil {
				t.Fatalf("Build() returned unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got.Adjacency, tt.adjacency) {
				t.Errorf("Adjacency = %v, want %v",
					got.Adjacency, tt.adjacency)
			}

			if !reflect.DeepEqual(got.InDegree, tt.inDegree) {
				t.Errorf("InDegree = %v, want %v",
					got.InDegree, tt.inDegree)
			}

			if !reflect.DeepEqual(got.Nodes, tt.nodes) {
				t.Errorf("Nodes = %v, want %v",
					got.Nodes, tt.nodes)
			}
		})
	}
}
