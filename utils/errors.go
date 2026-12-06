package utils

import "fmt"

type simpleErr string

func (e simpleErr) Error() string { return string(e) }

func Err(msg string) error { return simpleErr(msg) }

func sprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
