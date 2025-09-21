package thefarm

import (
	"errors"
	"fmt"
)

type CowValidationError struct {
	message string
	details int
}

func (e *CowValidationError) Error() string {
	return fmt.Sprintf("%d %s",
		e.details, e.message)
}

// TODO: define the 'DivideFood' function
func DivideFood(fc FodderCalculator, nc int) (float64, error) {
	fa, err := fc.FodderAmount(nc)
	if err != nil {
		return 0, err
	}
	ff, err := fc.FatteningFactor()
	if err != nil {
		return 0, err
	}
	return (fa * ff) / float64(nc), err
}

// TODO: define the 'ValidateInputAndDivideFood' function
func ValidateInputAndDivideFood(fc FodderCalculator, nc int) (float64, error) {
	if nc > 0 {
		return DivideFood(fc, nc)
	}
	return 0, errors.New("invalid number of cows")
}

// TODO: define the 'ValidateNumberOfCows' function
func ValidateNumberOfCows(nc int) error {
	switch {
	case nc < 0:
		return &CowValidationError{
			message: "cows are invalid: there are no negative cows",
			details: nc,
		}
	case nc == 0:
		return &CowValidationError{
			message: "cows are invalid: no cows don't need food",
			details: nc,
		}
	}
	return nil
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
