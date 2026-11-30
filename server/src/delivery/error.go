package delivery

import (
	"errors"
	"fmt"
)

// Error is why an email was not delivered. A permanent error, such as a recipient that does not exist (an SMTP 5xx
// reply), will not change by trying again; anything else, such as a full mailbox, greylisting or an unreachable
// server, is temporary and tried again later.
type Error struct {
	Message   string
	Permanent bool
}

func (e *Error) Error() string {
	return e.Message
}

// Permanentf is a permanent delivery error
func Permanentf(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...), Permanent: true}
}

// Temporaryf is a delivery error worth trying again later
func Temporaryf(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

// IsPermanent reports whether trying an email again cannot help
func IsPermanent(err error) bool {
	var deliveryError *Error

	return errors.As(err, &deliveryError) && deliveryError.Permanent
}
