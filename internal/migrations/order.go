package migrations

import (
	"errors"
	"sort"
)

var (
	ErrInvalidGraph = errors.New("migration graph contains duplicate or unknown identifiers")
	ErrCycle        = errors.New("migration graph contains a dependency cycle")
)

type Migration struct {
	ID        string
	DependsOn []string
}

func Order(input []Migration) ([]string, error) {
	byID := make(map[string]Migration, len(input))
	for _, migration := range input {
		if migration.ID == "" {
			return nil, ErrInvalidGraph
		}
		if _, exists := byID[migration.ID]; exists {
			return nil, ErrInvalidGraph
		}
		byID[migration.ID] = migration
	}
	indegree := make(map[string]int, len(input))
	dependents := make(map[string][]string, len(input))
	for _, migration := range input {
		seen := make(map[string]bool, len(migration.DependsOn))
		for _, dependency := range migration.DependsOn {
			if _, exists := byID[dependency]; !exists || dependency == migration.ID || seen[dependency] {
				return nil, ErrInvalidGraph
			}
			seen[dependency] = true
			indegree[migration.ID]++
			dependents[dependency] = append(dependents[dependency], migration.ID)
		}
	}
	ready := make([]string, 0)
	for id := range byID {
		if indegree[id] == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	order := make([]string, 0, len(input))
	for len(ready) > 0 {
		current := ready[0]
		ready = ready[1:]
		order = append(order, current)
		for _, dependent := range dependents[current] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				ready = append(ready, dependent)
				sort.Strings(ready)
			}
		}
	}
	if len(order) != len(input) {
		return nil, ErrCycle
	}
	return order, nil
}
