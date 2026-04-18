package app

import (
	"fmt"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/parser"
	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/service/pathfinding"
	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/service/solver"
	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/validation"
)

func Run(args []string) error {
	if err := validation.Args(args); err != nil {
		return fmt.Errorf("args validation: %w", err)
	}

	input, err := parser.Parse(args)
	if err != nil {
		return fmt.Errorf("parsing input: %w", err)
	}

	if err := validation.Input(input); err != nil {
		return fmt.Errorf("input validation: %w", err)
	}

	rightPathsInput, err := pathfinding.FindRightPaths(input)
	if err != nil {
		return fmt.Errorf("finding right paths: %w", err)
	}

	result, err := solver.Solve(rightPathsInput)
	if err != nil {
		return fmt.Errorf("solve function: %w", err)
	}

	fmt.Println(result)
	return nil
}
