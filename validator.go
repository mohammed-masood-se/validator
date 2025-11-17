package validator

import (
	"fmt"
	"strings"
)

// Validator collects validation errors for multiple fields.
// Call NewValidator() to create one, then use Check() or AddError().
type Validator struct {
	Errors map[string]string
}

func NewValidator() *Validator {
	return &Validator{
		Errors: map[string]string{},
	}
}

// Adds error onto the validator if one does not exist already for the same key.
// New errors for the same key will not replace the inital error.
// Use AddError where you cannot use Check().
func (v *Validator) AddError(key, message string) {
	if _, ok := v.Errors[key]; !ok {
		v.Errors[key] = message
	}
}

// Check uses the condition passed, if the condition is true it will add it as an error.
func (v *Validator) Check(condition bool, key, message string) {
	if condition {
		v.AddError(key, message)
	}
}

// Returns true if any error exists within the validator
func (v *Validator) HasErrors() bool {
	return len(v.Errors) > 0
}

func (v *Validator) Error() string {
	errStrings := []string{}

	for k, v := range v.Errors {
		errStrings = append(errStrings, fmt.Sprintf("'%v': %v", k, v))
	}
	return strings.Join(errStrings, "\n")
}
