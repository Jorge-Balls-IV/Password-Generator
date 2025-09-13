package generator

import "errors"

var (
	errNotInt   = errors.New("length/amount must be an integer")
	errWrongSum = errors.New("digits + symbols must be less than length of pswd")
)
