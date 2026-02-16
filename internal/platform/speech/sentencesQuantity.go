package speech

import (
	"context"
	"regexp"
)

type SentencesQuantity struct {
}

func NewSentencesQuantity() *SentencesQuantity {
	return &SentencesQuantity{}
}

func (w *SentencesQuantity) Execute(ctx context.Context, message string) (response int, err error) {
	re := regexp.MustCompile(`[.!?]+`)
	matches := re.FindAllString(message, -1)
	response = len(matches)

	return response, nil
}
