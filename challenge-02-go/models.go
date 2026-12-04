package main

// CrateOrder is the workflow input: one crate and the toy codes to build for it.
type CrateOrder struct {
	CrateID string   `json:"crateId"`
	Toys    []string `json:"toys"`
}

// ManufacturedToy is the output of ManufactureActivity: one toy off the bench.
type ManufacturedToy struct {
	Toy         string `json:"toy"`
	WeightGrams int    `json:"weightGrams"`
	Defective   bool   `json:"defective"`
}

// CrateManifest is the output of the workflow, built from the ManufactureActivity results.
type CrateManifest struct {
	CrateID          string   `json:"crateId"`
	ToyCount         int      `json:"toyCount"`
	BuiltCount       int      `json:"builtCount"`
	DefectiveToys    []string `json:"defectiveToys"`
	TotalWeightGrams int      `json:"totalWeightGrams"`
}

// Hard-coded reference data. No activity calls an external service.

type catalogueEntry struct {
	WeightGrams int
	Defective   bool
}

// toyCatalogue keys are upper-case; lookups upper-case the toy code first.
var toyCatalogue = map[string]catalogueEntry{
	"TRAIN":  {1200, false},
	"DOLL":   {450, false},
	"KITE":   {300, false},
	"ROBOT":  {2100, false},
	"DRUM":   {950, false},
	"BLOCKS": {600, false},
	"PUZZLE": {350, false},
	"YOYO":   {80, true},
}
