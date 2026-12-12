package imaptest

import "testing"

type StressCfg struct {
	ImaptestPath string
	Server       FuncProvideServer
	State        *StateArgs
	Clients      int
	SecondsToRun int

	// Save and dump IMAP session log.
	Rawlog bool

	// Fail if imaptest state machine check fails (not scripted test failure).
	FailOnStateError bool

	Additional *Args
}

func RunStress(t testing.TB, cfg StressCfg) {
	cfg.ImaptestPath = imaptestBinary(t, cfg.ImaptestPath)

	srv := cfg.Server(t)

	args := *cfg.Additional

	args.Host = srv.Host
	args.Port = srv.Port
	args.User = srv.Username
	args.Pass = srv.Password
	args.Secs = cfg.SecondsToRun
	args.Clients = cfg.Clients
	args.Rawlog = cfg.Rawlog

	// Test logger will fail the test if Error: is written to it.
	RunRaw(t, cfg.ImaptestPath, &args, cfg.FailOnStateError)
}
