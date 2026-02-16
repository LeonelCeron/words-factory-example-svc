package speech

import (
	"context"
	"regexp"
)

type WordsQuantity struct {
}

func NewWordsQuantity() *WordsQuantity {
	return &WordsQuantity{}
}

func (w *WordsQuantity) Execute(ctx context.Context, message string) (response int, err error) {
	re := regexp.MustCompile(`\b[\p{L}]+\b`)
	matches := re.FindAllString(message, -1)
	response = len(matches)

	return response, nil
}
