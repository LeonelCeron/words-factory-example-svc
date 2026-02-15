package speech

import "context"

type Processor interface {
	Execute(ctx context.Context, message string) (response int, err error)
}
