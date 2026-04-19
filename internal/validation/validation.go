package validation

import (
	"errors"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/model"
)

func Args(args []string) error {
	argsLength := len(args)

	if argsLength == 0 {
		return errors.New("argument list not provided")
	}

	if argsLength > 1 {
		return errors.New("argument list exceeded")
	}

	return nil
}

func Input(input *model.Input) error {
	return nil
}
