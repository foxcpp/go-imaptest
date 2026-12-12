package imaptest

import "testing"

type StressCfg struct {
	ImaptestPath string
	Server       FuncProvideServer
	State        *StateArgs
	Clients      int
	SecondsToRun int
	Rawlog       bool
}

func RunStress(t testing.TB, cfg StressCfg) {
	cfg.ImaptestPath = imaptestBinary(t, cfg.ImaptestPath)

	srv := cfg.Server(t)

	// Test logger will fail the test if Error: is written to it.
	RunRaw(t, cfg.ImaptestPath, &Args{
		Host:    srv.Host,
		Port:    srv.Port,
		User:    srv.Username,
		Pass:    srv.Password,
		Secs:    cfg.SecondsToRun,
		Clients: cfg.Clients,
		Rawlog:  cfg.Rawlog,
	})
}
