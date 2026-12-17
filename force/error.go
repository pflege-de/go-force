package force

import (
	"fmt"
	"slices"
	"strings"
)

const (
	invalidSessionErrorCode = "INVALID_SESSION_ID"
)

// ApiErrors to handle salesforce api responses.
type ApiErrors []*ApiError

type ApiError struct {
	Fields           []string `json:"fields,omitempty" force:"fields,omitempty"`
	Message          string   `json:"message,omitempty" force:"message,omitempty"`
	ErrorCode        string   `json:"errorCode,omitempty" force:"errorCode,omitempty"`
	ErrorName        string   `json:"error,omitempty" force:"error,omitempty"`
	ErrorDescription string   `json:"error_description,omitempty" force:"error_description,omitempty"`
}

// Callers get single errors as elements of [ApiErrors], so *ApiError is the error form, not ApiError.
var _ error = (*ApiError)(nil)

func (e ApiErrors) Error() string {
	return e.String()
}

func (e ApiErrors) String() string {
	s := make([]string, len(e))
	for i, err := range e {
		s[i] = err.String()
	}

	return strings.Join(s, "\n")
}

func (e ApiErrors) Validate() bool {
	return len(e) != 0
}

func (e ApiErrors) Expired() bool {
	return slices.ContainsFunc(e, func(err *ApiError) bool { return err.ErrorCode == invalidSessionErrorCode })
}

func (e ApiError) Error() string {
	return e.String()
}

func (e ApiError) String() string {
	return fmt.Sprintf("%#v", e)
}

func (e ApiError) Validate() bool {
	return len(e.Fields) != 0 || len(e.Message) != 0 || len(e.ErrorCode) != 0 || len(e.ErrorName) != 0 || len(e.ErrorDescription) != 0
}

type FailedResultsError struct {
	ApiError
	SfId string `json:"sf__Id"`
}

func (e FailedResultsError) Validate() bool {
	return len(e.Fields) != 0 || len(e.Message) != 0 || len(e.ErrorCode) != 0 ||
		len(e.ErrorName) != 0 || len(e.ErrorDescription) != 0 || len(e.SfId) != 0
}
