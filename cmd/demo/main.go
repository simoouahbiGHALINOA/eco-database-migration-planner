package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-database-migration-planner/internal/migrations"
)

func main() {
	order, err := migrations.Order([]migrations.Migration{
		{ID: "002-index", DependsOn: []string{"001-schema"}},
		{ID: "001-schema"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(order)
}
