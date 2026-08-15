package farm

import "errors"

var ErrInvalidFormat = errors.New("ERROR: invalid data format")

// FormatError wraps ErrInvalidFormat with a specific, human readable reason.
func FormatError(reason string) error {
	if reason == "" {
		return ErrInvalidFormat
	}
	return errors.New(ErrInvalidFormat.Error() + ", " + reason)
}
