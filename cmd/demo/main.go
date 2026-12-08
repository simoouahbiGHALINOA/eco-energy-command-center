package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-energy-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "meter-reading", Priority: 5},
		{ID: "secondary", Action: "meter-reading", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Energy operations: %v\n", result.Accepted)
}
