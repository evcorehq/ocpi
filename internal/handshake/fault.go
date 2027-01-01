package handshake

// FaultError is an error of our own that comes together with an answer of the
// other platform, for example of our database. Its text hides the cause, so
// that an operator can read the whole error. The cause is for the log.
type FaultError struct{ Cause error }

// Error implements the error interface.
func (FaultError) Error() string { return "a fault of our own, see the log" }

// Unwrap returns the cause.
func (f FaultError) Unwrap() error { return f.Cause }
