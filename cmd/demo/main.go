package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-logistics-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "movement", Priority: 5},
		{ID: "secondary", Action: "movement", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Logistics operations: %v\n", result.Accepted)
}
