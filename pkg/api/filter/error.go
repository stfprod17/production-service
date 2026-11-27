package filter

import "fmt"

func ErrInvalidFilter(err error) error { return fmt.Errorf("invalid filter: %w", err) }
