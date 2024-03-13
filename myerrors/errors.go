package myerrors

import "github.com/pkg/errors"

var (
	NonExpectHttpStatusCode = errors.New("non expect http status code")
)
