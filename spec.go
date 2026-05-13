package golem

import (
	"context"
	"fmt"
)

type noInput struct{}

type commandSpec[Input any, Output any] struct {
	build func(input Input) (string, error)
	parse func(command string, input Input, raw string) (Output, error)
}

func executeCommand[Input any, Output any](
	ctx context.Context,
	executor Executor,
	spec commandSpec[Input, Output],
	input Input,
) (*Response[Output], error) {
	ctxErr := ctx.Err()
	if ctxErr != nil {
		return nil, fmt.Errorf("context check: %w", ctxErr)
	}

	command, err := spec.build(input)
	if err != nil {
		return nil, err
	}

	raw, err := executor.Execute(command)
	if err != nil {
		return nil, fmt.Errorf("execute %q: %w", command, err)
	}

	ctxErr = ctx.Err()
	if ctxErr != nil {
		return nil, fmt.Errorf("context check: %w", ctxErr)
	}

	output, err := spec.parse(command, input, raw)
	if err != nil {
		return nil, err
	}

	return &Response[Output]{
		Command: command,
		Data:    output,
	}, nil
}
