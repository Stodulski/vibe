package sentryx

import "errors"

// reportedError marks an error whose failure has already been alerted.
type reportedError struct{ err error }

func (r reportedError) Error() string { return r.err.Error() }
func (r reportedError) Unwrap() error { return r.err }

// AlreadyReported wraps err to say its failure was already alerted. The error
// text and its chain are unchanged; the log bridge does not send a record
// whose error attribute carries the mark, so every layer that logs the error
// on its way up (and every webhook retry) adds no new event. A later stage
// that needs a person of its own (a webhook out of retries, a refund
// exhausted) still alerts with sentryx.Alert.
func AlreadyReported(err error) error {
	if err == nil {
		return nil
	}
	return reportedError{err: err}
}

func wasReported(err error) bool {
	var r reportedError
	return errors.As(err, &r)
}
