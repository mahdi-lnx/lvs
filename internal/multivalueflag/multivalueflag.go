// multivalueflag implements a cli flag that can have multiple values
package multivalueflag

import (
	"errors"
	"strings"
)

// MultiValueFlag defines a multi-value flag
type MultiValueFlag[T ~string] struct {
	// flagName defines the name of the flag
	FlagName string

	// defaultValues define the default values of the flag
	//
	// defaultValues will never be mutated
	DefaultValues []T

	// newValues define user provided values for the flag
	newValues []T

	// defaultValuesDiscarded is a state used internally
	defaultValuesDiscarded bool
}

// String returns the default values of the flag
func (mvf *MultiValueFlag[T]) String() string {
	defaultValues := make([]string, len(mvf.DefaultValues))

	for i, value := range mvf.DefaultValues {
		defaultValues[i] = string(value)
	}

	return strings.Join(defaultValues, ", ")
}

// Set sets new flag values
func (mvf *MultiValueFlag[T]) Set(arg string) error {
	arg = strings.TrimSpace(arg)

	if !mvf.defaultValuesDiscarded {
		mvf.defaultValuesDiscarded = true
	}

	if arg == "" {
		// "" means the user doesnt want to ignore any path
		mvf.newValues = nil
		return nil
	}

	// even if the a prev --ignore="" was provided, the arg currently provided to this function
	// takes precedence

	for path := range strings.SplitSeq(arg, ",") {
		path = strings.TrimSpace(path)

		if path == "" {
			return errors.New("malformed path")
		}

		mvf.newValues = append(mvf.newValues, T(path))
	}

	return nil
}

// GetFinalFlagValue returns the final values of the flag
func (mvf *MultiValueFlag[T]) GetFinalFlagValue() []T {
	if mvf.defaultValuesDiscarded {
		return mvf.newValues
	}
	return mvf.DefaultValues
}
