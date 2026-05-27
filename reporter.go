package check

import (
	"io"
	"sync"
)

// -----------------------------------------------------------------------
// Output writer manages atomic output writing according to settings.

type outputWriter struct {
	m                    sync.Mutex
	writer               io.Writer
	wroteCallProblemLast bool
	Stream               bool
	Verbose              bool
}

func newOutputWriter(writer io.Writer, stream, verbose bool) *outputWriter {
	_ = "STUB: not implemented"
	return nil
}

func (ow *outputWriter) Write(content []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (ow *outputWriter) WriteCallStarted(label string, c *C) { _ = "STUB: not implemented"; return }

func (ow *outputWriter) WriteCallProblem(label string, c *C) { _ = "STUB: not implemented"; return }

func (ow *outputWriter) WriteCallSuccess(label string, c *C) { _ = "STUB: not implemented"; return }

// TODO Use a buffer here.

// Resist temptation of using line as prefix above due to race.

func renderCallHeader(label string, c *C, prefix, suffix string) string {
	_ = "STUB: not implemented"
	return ""
}
