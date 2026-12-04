package main

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/dapr/durabletask-go/workflow"
)

// ExtractWishesActivity is step 1: find catalogue keywords in the letter text and return their codes in catalogue order.
func ExtractWishesActivity(ctx workflow.ActivityContext) (any, error) {
	var letter Letter
	if err := ctx.GetInput(&letter); err != nil {
		return nil, err
	}

	codes := []string{}
	for _, entry := range catalogue {
		pattern := `(?i)\b` + regexp.QuoteMeta(entry.Keyword) + `\b`
		if regexp.MustCompile(pattern).MatchString(letter.Text) {
			codes = append(codes, entry.Code)
		}
	}

	log.Printf("ExtractWishes %s: [%s]", letter.LetterID, strings.Join(codes, ", "))
	return ExtractedWishes{LetterID: letter.LetterID, ChildName: letter.ChildName, WishCodes: codes}, nil
}

// CheckNiceListActivity is step 2: look up the child's nice-list score and pass it on together with the wishes.
func CheckNiceListActivity(ctx workflow.ActivityContext) (any, error) {
	var wishes ExtractedWishes
	if err := ctx.GetInput(&wishes); err != nil {
		return nil, err
	}

	// A child missing from the nice list scores 0 (and so gets coal).
	score := niceList[strings.ToLower(wishes.ChildName)]

	log.Printf("CheckNiceList %s: %d", wishes.ChildName, score)
	return NiceListResult{LetterID: wishes.LetterID, ChildName: wishes.ChildName, WishCodes: wishes.WishCodes, NiceScore: score}, nil
}

// AssignGiftActivity is step 3: from the wishes and score, return GIFT-<first wish>-<digits> or COAL-<digits>.
func AssignGiftActivity(ctx workflow.ActivityContext) (any, error) {
	var input NiceListResult
	if err := ctx.GetInput(&input); err != nil {
		return nil, err
	}

	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, input.LetterID)

	// Spec is silent on a nice child with no recognised wishes; treat that as coal.
	giftCode := fmt.Sprintf("COAL-%s", digits)
	if input.NiceScore >= niceThreshold && len(input.WishCodes) > 0 {
		giftCode = fmt.Sprintf("GIFT-%s-%s", input.WishCodes[0], digits)
	}

	log.Printf("AssignGift %s: %s", input.ChildName, giftCode)
	return GiftAssignment{ChildName: input.ChildName, WishCodes: input.WishCodes, NiceScore: input.NiceScore, GiftCode: giftCode}, nil
}
