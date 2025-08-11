package auditer

import "errors"

var (
	ErrDBNotSet    = errors.New("DB not set in config")
	ErrTxNotSet    = errors.New("tx db not set in Tx")
	ErrTopicNotSet = errors.New("audit log topic not set")
)
