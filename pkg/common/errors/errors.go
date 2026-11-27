package errors

import (
	"errors"
	"fmt"
)

func Wrap(err error, message string) error { return fmt.Errorf("%s: %w", message, err) }
func Is(err, target error) bool            { return errors.Is(err, target) }
