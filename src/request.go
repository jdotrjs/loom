package loom

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/bytedance/go-tagexpr/v2/binding"

	"github.com/jdotrjs/nonstdlib/set"
)

var ErrVariableNotFound = errors.New("expected arg not found")
var ErrInvalidOption = errors.New("invalid option selected")

type Request[T any] struct {
	Input T
	*http.Request
}

func (r Request[T]) PathParams() binding.PathParams {
	return pathParams{r.Request}
}

type pathParams struct{ *http.Request }

func (pp pathParams) Get(name string) (string, bool) {
	v := pp.Request.PathValue(name)
	return v, v != ""
}

func (r Request[T]) PathInt(name string, dest *int) error {
	value := r.PathValue(name)
	if value == "" {
		return fmt.Errorf("%s: %w", name, ErrVariableNotFound)
	}

	if intValue, err := strconv.Atoi(value); err != nil {
		return err
	} else {
		*dest = intValue
		return nil
	}
}

func (r Request[T]) PathInt64(name string, dest *int64) error {
	value := r.PathValue(name)
	if value == "" {
		return fmt.Errorf("%s: %w", name, ErrVariableNotFound)
	}

	if intValue, err := strconv.ParseInt(value, 10, 64); err != nil {
		return err
	} else {
		*dest = intValue
		return nil
	}
}

// Retrieve a variable from the query string by name and validate that it
// is one of a set of provided options. If no variable is passed return
// ErrVariableNotFound
func (r Request[T]) QsChoice(name string, dest *string, options set.Set[string]) error {
	query := r.URL.Query()
	values, ok := query[name]
	if !ok || len(values) == 0 || values[0] == "" {
		return ErrVariableNotFound
	}

	choice := values[0]
	if options.Has(choice) {
		*dest = choice
		return nil
	}

	return ErrInvalidOption
}

// Retrieve a variable from the query string by name and validate it is one of
// the provided options. If no voriable is found returns the specified fallback
// value.
func (r Request[T]) QsChoiceD(name string, dest *string, options set.Set[string], fallback string) error {
	if err := r.QsChoice(name, dest, options); errors.Is(err, ErrVariableNotFound) {
		*dest = fallback
	} else if err != nil {
		return err
	}
	return nil
}

func (r Request[T]) QsBool(name string, dest *bool) error {
	query := r.URL.Query()
	values, ok := query[name]
	if !ok {
		return fmt.Errorf("%s: %w", name, ErrVariableNotFound)
	}
	if len(values) == 1 && values[0] == "" {
		// treat no specified value as a true
		*dest = true
		return nil
	}
	if parsed, err := strconv.ParseBool(values[0]); err != nil {
		return err
	} else {
		*dest = parsed
		return nil
	}
}

func (r Request[T]) QsBoolD(name string, dest *bool, fallback bool) error {
	if err := r.QsBool(name, dest); errors.Is(err, ErrVariableNotFound) {
		*dest = fallback
		return nil
	} else if err != nil {
		return err
	}
	return nil
}
