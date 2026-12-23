package imaptest

import (
	"bytes"
	"os/exec"
	"testing"
)

func imaptestBinary(t testing.TB, override string) string {
	if override != "" {
		return override
	}

	imaptestGlobal, err := exec.LookPath("imaptest")
	if err != nil || imaptestGlobal == "" {
		t.Skip("No imaptest binary specified or available in PATH")
	}

	return imaptestGlobal
}

// RunRaw starts imaptest with provided args and minimal preparation to capture
// output. You generally should use more specific wrappers like RunStress and RunScripted.
func RunRaw(t testing.TB, binaryPath string, args *Args, failOnStateError bool) (output []byte) {
	t.Helper()

	resolvedBinaryPath := imaptestBinary(t, binaryPath)

	var imaptestOut bytes.Buffer
	cmd := exec.CommandContext(t.Context(), resolvedBinaryPath, args.AsSlice()...)
	// imaptest writes its rawlog files into its working directory.
	// Scope that to the child process instead of calling os.Chdir,
	// which would change the CWD of the whole test process and race
	// with the other parallel subtests.
	cmd.Dir = t.ArtifactDir()
	cmd.Stdout = &imaptestOut
	cmd.Stderr = testLogWriter(t, "imaptest", failOnStateError)
	t.Log("running", cmd.Path, cmd.Args, "in", cmd.Dir)
	if err := cmd.Run(); err != nil {
		t.Error(err)
	}

	return imaptestOut.Bytes()
}
