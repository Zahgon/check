package check

// TestName returns the current test name in the form "SuiteName.TestName"
func (c *C) TestName() string {
	_ = "STUB: not implemented"

	// -----------------------------------------------------------------------
	// Basic succeeding/failing logic.
	return ""
}

// Failed returns whether the currently running test has already failed.
func (c *C) Failed() bool { _ = "STUB: not implemented"; return false }

// Fail marks the currently running test as failed.
//
// Something ought to have been previously logged so the developer can tell
// what went wrong. The higher level helper functions will fail the test
// and do the logging properly.
func (c *C) Fail() { _ = "STUB: not implemented"; return }

// FailNow marks the currently running test as failed and stops running it.
// Something ought to have been previously logged so the developer can tell
// what went wrong. The higher level helper functions will fail the test
// and do the logging properly.
func (c *C) FailNow() { _ = "STUB: not implemented"; return }

// Succeed marks the currently running test as succeeded, undoing any
// previous failures.
func (c *C) Succeed() { _ = "STUB: not implemented"; return }

// SucceedNow marks the currently running test as succeeded, undoing any
// previous failures, and stops running the test.
func (c *C) SucceedNow() { _ = "STUB: not implemented"; return }

// ExpectFailure informs that the running test is knowingly broken for
// the provided reason. If the test does not fail, an error will be reported
// to raise attention to this fact. This method is useful to temporarily
// disable tests which cover well known problems until a better time to
// fix the problem is found, without forgetting about the fact that a
// failure still exists.
func (c *C) ExpectFailure(reason string) { _ = "STUB: not implemented"; return }

// Skip skips the running test for the provided reason. If run from within
// SetUpTest, the individual test being set up will be skipped, and if run
// from within SetUpSuite, the whole suite is skipped.
func (c *C) Skip(reason string) { _ = "STUB: not implemented"; return }

// -----------------------------------------------------------------------
// Basic logging.

// GetTestLog returns the current test error output.
func (c *C) GetTestLog() string { _ = "STUB: not implemented"; return "" }

// Log logs some information into the test error output.
// The provided arguments are assembled together into a string with fmt.Sprint.
func (c *C) Log(args ...interface{}) {
	_ = "STUB: not implemented"

	// Log logs some information into the test error output.
	// The provided arguments are assembled together into a string with fmt.Sprintf.
	return
}

func (c *C) Logf(format string, args ...interface{}) { _ = "STUB: not implemented"; return }

// Output enables *C to be used as a logger in functions that require only
// the minimum interface of *log.Logger.
func (c *C) Output(calldepth int, s string) error { _ = "STUB: not implemented"; return nil }

// Error logs an error into the test error output and marks the test as failed.
// The provided arguments are assembled together into a string with fmt.Sprint.
func (c *C) Error(args ...interface{}) { _ = "STUB: not implemented"; return }

// Errorf logs an error into the test error output and marks the test as failed.
// The provided arguments are assembled together into a string with fmt.Sprintf.
func (c *C) Errorf(format string, args ...interface{}) { _ = "STUB: not implemented"; return }

// Fatal logs an error into the test error output, marks the test as failed, and
// stops the test execution. The provided arguments are assembled together into
// a string with fmt.Sprint.
func (c *C) Fatal(args ...interface{}) { _ = "STUB: not implemented"; return }

// Fatlaf logs an error into the test error output, marks the test as failed, and
// stops the test execution. The provided arguments are assembled together into
// a string with fmt.Sprintf.
func (c *C) Fatalf(format string, args ...interface{}) { _ = "STUB: not implemented"; return }

// -----------------------------------------------------------------------
// Generic checks and assertions based on checkers.

// Check verifies if the first value matches the expected value according
// to the provided checker. If they do not match, an error is logged, the
// test is marked as failed, and the test execution continues.
//
// Some checkers may not need the expected argument (e.g. IsNil).
//
// If the last value in args implements CommentInterface, it is used to log
// additional information instead of being passed to the checker (see Commentf
// for an example).
func (c *C) Check(obtained interface{}, checker Checker, args ...interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// Assert ensures that the first value matches the expected value according
// to the provided checker. If they do not match, an error is logged, the
// test is marked as failed, and the test execution stops.
//
// Some checkers may not need the expected argument (e.g. IsNil).
//
// If the last value in args implements CommentInterface, it is used to log
// additional information instead of being passed to the checker (see Commentf
// for an example).
func (c *C) Assert(obtained interface{}, checker Checker, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

func (c *C) internalCheck(funcName string, obtained interface{}, checker Checker, args ...interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// If the last argument is a bug info, extract it out.

// Copy since it may be mutated by Check.

// Do the actual check.
