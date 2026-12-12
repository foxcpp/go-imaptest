package imaptest

import (
	"io"
	"strings"
	"testing"
)

const errorLogPrefix = "Error: "

type writer struct {
	t      testing.TB
	prefix string
}

func (w writer) Write(p []byte) (n int, err error) {
	w.t.Helper()

	pStr := string(p)
	if strings.HasPrefix(pStr, errorLogPrefix) {
		w.t.Error(w.prefix + ": " + strings.TrimRight(pStr, "\r\n"))
	} else {
		w.t.Log(w.prefix + ": " + strings.TrimRight(pStr, "\r\n"))
	}

	return len(p), nil
}

func testLogWriter(t testing.TB, prefix string) io.Writer {
	return writer{t: t, prefix: prefix}
}
