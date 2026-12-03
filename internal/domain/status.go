package domain

import (
	"errors"
	"fmt"
)

var ErrIllegalStatusTransition = errors.New("transisi status dokumen tidak diizinkan")

type StatusTransitionError struct {
	Document string
	From     string
	To       string
}

func (e *StatusTransitionError) Error() string {
	return fmt.Sprintf("%s: %s (%q -> %q)", ErrIllegalStatusTransition, e.Document, e.From, e.To)
}

func (e *StatusTransitionError) Unwrap() error {
	return ErrIllegalStatusTransition
}
