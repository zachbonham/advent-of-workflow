package main

// Letter is the workflow input: one letter arriving through the pneumatic tube.
type Letter struct {
	LetterID  string `json:"letterId"`
	ChildName string `json:"childName"`
	Text      string `json:"text"`
}

// ExtractedWishes is the output of ExtractWishesActivity and the input of CheckNiceListActivity.
type ExtractedWishes struct {
	LetterID  string   `json:"letterId"`
	ChildName string   `json:"childName"`
	WishCodes []string `json:"wishCodes"`
}

// NiceListResult is the output of CheckNiceListActivity and the input of AssignGiftActivity.
type NiceListResult struct {
	LetterID  string   `json:"letterId"`
	ChildName string   `json:"childName"`
	WishCodes []string `json:"wishCodes"`
	NiceScore int      `json:"niceScore"`
}

// GiftAssignment is the output of AssignGiftActivity and of the workflow.
type GiftAssignment struct {
	ChildName string   `json:"childName"`
	WishCodes []string `json:"wishCodes"`
	NiceScore int      `json:"niceScore"`
	GiftCode  string   `json:"giftCode"`
}

// Hard-coded reference data. No activity calls an external service.

type catalogueEntry struct{ Keyword, Code string }

// catalogue order matters: wish codes are returned in catalogue order.
var catalogue = []catalogueEntry{
	{"bicycle", "BIK"},
	{"chemistry set", "CHM"},
	{"kite", "KIT"},
	{"puppy", "PUP"},
}

// niceList keys are lower-case; lookups are case-insensitive.
var niceList = map[string]int{
	"ada": 92,
	"bo":  50,
	"cy":  31,
}

const niceThreshold = 70
