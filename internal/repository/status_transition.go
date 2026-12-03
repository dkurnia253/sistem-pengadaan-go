package repository

import "errors"

type StatusTransitionValidator func(from, to string) error

func validateStatusTransition(validate StatusTransitionValidator, from, to string) error {
	if validate == nil {
		return errors.New("status transition validator is required")
	}
	return validate(from, to)
}
