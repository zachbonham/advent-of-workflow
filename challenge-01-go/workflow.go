package main

import "github.com/dapr/durabletask-go/workflow"

// LetterTubeWorkflow chains three activities: each one is scheduled by the workflow
// and receives the previous activity's output.
//
// Activities are passed as function values, so their registered names come from the
// function names (Go's equivalent of nameof).
func LetterTubeWorkflow(ctx *workflow.WorkflowContext) (any, error) {
	var letter Letter
	if err := ctx.GetInput(&letter); err != nil {
		return nil, err
	}

	var wishes ExtractedWishes
	if err := ctx.CallActivity(ExtractWishesActivity, workflow.WithActivityInput(letter)).Await(&wishes); err != nil {
		return nil, err
	}

	var niceResult NiceListResult
	if err := ctx.CallActivity(CheckNiceListActivity, workflow.WithActivityInput(wishes)).Await(&niceResult); err != nil {
		return nil, err
	}

	var gift GiftAssignment
	if err := ctx.CallActivity(AssignGiftActivity, workflow.WithActivityInput(niceResult)).Await(&gift); err != nil {
		return nil, err
	}

	return gift, nil
}
