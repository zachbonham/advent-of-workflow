package main

import (
	"log"
	"strings"
	"time"

	"github.com/dapr/durabletask-go/workflow"
)

// ManufactureActivity builds one toy: it looks the code up in the catalogue and returns its weight
// and whether it is defective. It never returns an error for a defective toy: that is a result.
func ManufactureActivity(ctx workflow.ActivityContext) (any, error) {
	var toy string
	if err := ctx.GetInput(&toy); err != nil {
		return nil, err
	}

	// A short bench time, so the parallel run is visible in the Event History timestamps.
	time.Sleep(500 * time.Millisecond)

	// The spec only covers catalogue toys. An unknown code is reported as defective with no weight.
	result := ManufacturedToy{Toy: toy, WeightGrams: 0, Defective: true}
	if entry, ok := toyCatalogue[strings.ToUpper(toy)]; ok {
		result = ManufacturedToy{Toy: toy, WeightGrams: entry.WeightGrams, Defective: entry.Defective}
	}

	log.Printf("Manufacture %s: %d g, defective=%t", result.Toy, result.WeightGrams, result.Defective)
	return result, nil
}
