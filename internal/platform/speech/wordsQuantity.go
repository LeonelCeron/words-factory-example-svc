package speech

import (
	"context"
	"regexp"
)

type WordsQuantity struct {
	re *regexp.Regexp
}

func NewWordsQuantity(pattern string) (*WordsQuantity, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &WordsQuantity{re: re}, nil
}

func (w *WordsQuantity) Execute(ctx context.Context, message string) (response int, err error) {
	matches := w.re.FindAllString(message, -1)
	response = len(matches)

	return response, nil
}
