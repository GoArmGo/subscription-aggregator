package domain

import "errors"

var (
	ErrNotFound         = errors.New("subscription not found")
	ErrValidationFailed = errors.New("validation failed")
	ErrInvalidPeriod    = errors.New("invalid period for cost calculation")
)
