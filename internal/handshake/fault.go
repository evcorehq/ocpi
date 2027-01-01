package handshake

// FaultError is an error of our own that comes together with an answer of the
// other platform, for example of our database. Its text hides the cause, so
// that an operator can read the whole error. The cause is for the log.
type FaultError struct{ Cause error }

// Error implements the error interface.
func (FaultError) Error() string { return "a fault of our own, see the log" }

// Unwrap returns the cause.
func (f FaultError) Unwrap() error { return f.Cause }

// Causes returns the cause of each [FaultError] in err.
func Causes(err error) []error {
	//nolint:errorlint // this walks the whole tree, and errors.As stops early
	switch known := err.(type) {
	case FaultError:
		return []error{known.Cause}
	case interface{ Unwrap() []error }:
		var causes []error
		for _, part := range known.Unwrap() {
			causes = append(causes, Causes(part)...)
		}

		return causes
	case interface{ Unwrap() error }:
		return Causes(known.Unwrap())
	default:
		return nil
	}
}
