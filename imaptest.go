package imaptest

import "testing"

type TestServer struct {
	Host     string
	Port     int
	Username string
	Password string
}

// FuncProvideServer provides a running and configured IMAP server to the
// imaptest runner function. FuncProvideServer implementation cleans
// server resources using t.Cleanup or via other similar means.
//
// When running scripted tests, FuncProviderServer will be called
// for each test to provide a clean server instance so it should be
// generally cheap to setup. Configurations that require expensive
// startup should internally reuse it and clean up accordingly.
type FuncProvideServer = func(t testing.TB) TestServer
