package speech

import "words-factory-example-svc/internal"

type Provider interface {
	Get(method string) (Processor, error)
}

type executeProvider struct {
	executions map[string]Processor
}

func (ep *executeProvider) Get(method string) (Processor, error) {
	p, ok := ep.executions[method]
	if !ok {
		return nil, internal.ErrExecuteMethodNotFound
	}

	return p, nil
}

func NewFactory(executions map[string]Processor) Provider {
	return &executeProvider{
		executions: executions,
	}
}
