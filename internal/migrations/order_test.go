package migrations

import (
	"errors"
	"reflect"
	"testing"
)

func TestOrderRespectsDependenciesAndIsStable(t *testing.T) {
	got, err := Order([]Migration{
		{ID: "003-report", DependsOn: []string{"002-data"}},
		{ID: "002-data", DependsOn: []string{"001-schema"}},
		{ID: "001-schema"},
		{ID: "000-independent"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"000-independent", "001-schema", "002-data", "003-report"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Order() = %v, want %v", got, want)
	}
}

func TestOrderRejectsUnknownDependencyAndCycle(t *testing.T) {
	_, err := Order([]Migration{{ID: "one", DependsOn: []string{"missing"}}})
	if !errors.Is(err, ErrInvalidGraph) {
		t.Fatalf("Order() error = %v, want invalid graph", err)
	}
	_, err = Order([]Migration{{ID: "one", DependsOn: []string{"two"}}, {ID: "two", DependsOn: []string{"one"}}})
	if !errors.Is(err, ErrCycle) {
		t.Fatalf("Order() error = %v, want cycle", err)
	}
}
