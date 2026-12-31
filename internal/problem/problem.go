// Package problem describes application failures without choosing a language.
package problem

import "fmt"

type Code string

const (
	InvalidRegions      Code = "invalidRegions"
	InvalidRegion       Code = "invalidRegion"
	ExpectedObject      Code = "expectedObject"
	TrailingData        Code = "trailingData"
	NoEntries           Code = "noEntries"
	RegionSync          Code = "regionSync"
	IncompatibleCatalog Code = "incompatibleCatalog"
	InvalidCatalogEntry Code = "invalidCatalogEntry"
	TooManyBytes        Code = "tooManyBytes"
	InvalidJPEG         Code = "invalidJPEG"
	TooManyPixels       Code = "tooManyPixels"
	CorruptJPEG         Code = "corruptJPEG"
	InvalidIcon         Code = "invalidIcon"
	InvalidJobs         Code = "invalidJobs"
	DownloadFailures    Code = "downloadFailures"
)

type Error struct {
	Code  Code
	Args  []any
	Cause error
}

func (c Code) New(args ...any) error { return &Error{Code: c, Args: args} }

func (c Code) Wrap(cause error, args ...any) error {
	return &Error{Code: c, Args: args, Cause: cause}
}

func (e *Error) Unwrap() error { return e.Cause }

// Error is a diagnostic for logs. Presenters render Code and Args in their locale.
func (e *Error) Error() string {
	s := string(e.Code)
	if len(e.Args) > 0 {
		s += fmt.Sprint(e.Args)
	}
	if e.Cause != nil {
		s += ": " + e.Cause.Error()
	}
	return s
}
