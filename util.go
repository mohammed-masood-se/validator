package validator

import "errors"

// Util function to check if the error passed is of type Validator.
// Returns both the validator error and a boolean which will be true if it is a Validator error
func IsValidatorError(err error) (*Validator, bool) {
	var v *Validator
	if errors.As(err, &v) {
		return v, true
	}
	return nil, false
}
