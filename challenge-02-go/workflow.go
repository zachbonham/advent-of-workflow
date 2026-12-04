package main

import "github.com/dapr/durabletask-go/workflow"

// AssemblyBayWorkflow is a fan-out / fan-in: it schedules one ManufactureActivity per toy without
// waiting, then awaits all of the tasks and builds the crate manifest from their results.
//
// Activities are passed as function values, so their registered names come from the
// function names (Go's equivalent of nameof).
func AssemblyBayWorkflow(ctx *workflow.WorkflowContext) (any, error) {
	var crate CrateOrder
	if err := ctx.GetInput(&crate); err != nil {
		return nil, err
	}

	// Fan out: schedule every activity first and keep the tasks.
	tasks := make([]workflow.Task, 0, len(crate.Toys))
	for _, toy := range crate.Toys {
		tasks = append(tasks, ctx.CallActivity(ManufactureActivity, workflow.WithActivityInput(toy)))
	}

	// Fan in: only now wait for the tasks, which are all already scheduled. Results stay in input order.
	toys := make([]ManufacturedToy, len(tasks))
	for i, task := range tasks {
		if err := task.Await(&toys[i]); err != nil {
			return nil, err
		}
	}

	manifest := CrateManifest{CrateID: crate.CrateID, ToyCount: len(toys), DefectiveToys: []string{}}
	for _, toy := range toys {
		if toy.Defective {
			manifest.DefectiveToys = append(manifest.DefectiveToys, toy.Toy)
			continue
		}
		manifest.BuiltCount++
		manifest.TotalWeightGrams += toy.WeightGrams
	}
	return manifest, nil
}
