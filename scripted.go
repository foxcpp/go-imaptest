package imaptest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ScriptedConfig struct {
	ImaptestPath string
	Server       FuncProvideServer
	Rawlog       bool

	// Disable parallel execution for multiple tests.
	NoParallel bool

	// Fail if imaptest state machine check fails (not scripted test failure).
	FailOnStateError bool
}

type scriptedTest struct {
	Name string

	TestFile string
	MboxFile string
}

func collectTests(t testing.TB, scriptsDir string) map[string]*scriptedTest {
	var err error
	scriptsDir, err = filepath.Abs(scriptsDir)
	if err != nil {
		t.Fatal(err)
	}

	scriptedFiles, err := os.ReadDir(scriptsDir)
	if err != nil {
		t.Fatal(err)
	}
	tests := make(map[string]*scriptedTest, len(scriptedFiles))
	// Collect test files.
	for _, file := range scriptedFiles {
		if file.IsDir() {
			continue
		}
		ext := filepath.Ext(file.Name())
		if ext != "" {
			continue
		}

		mboxPath := filepath.Join(scriptsDir, file.Name()+".mbox")
		_, err := os.Stat(mboxPath)
		if err != nil {
			if os.IsNotExist(err) {
				mboxPath = filepath.Join(scriptsDir, "default.mbox")
			} else {
				t.Fatal(err)
			}
		}

		tests[file.Name()] = &scriptedTest{
			Name:     file.Name(),
			TestFile: filepath.Join(scriptsDir, file.Name()),
			MboxFile: mboxPath,
		}
	}
	// Override mbox files if relevant
	for _, file := range scriptedFiles {
		if file.IsDir() {
			continue
		}
		ext := filepath.Ext(file.Name())
		if ext == ".mbox" {
			test, ok := tests[file.Name()]
			if !ok {
				continue
			}
			test.MboxFile = filepath.Join(scriptsDir, file.Name())
		}
	}

	return tests
}

func RunScriptedDir(t *testing.T, cfg ScriptedConfig, testsDirectory string) {
	t.Helper()

	tests := collectTests(t, testsDirectory)

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			if !cfg.NoParallel {
				t.Parallel()
			}

			runScripted(t, cfg, test)
		})
	}
}

func RunScripted(t testing.TB, cfg ScriptedConfig, script, mbox string) {
	t.Helper()

	cfg.ImaptestPath = imaptestBinary(t, cfg.ImaptestPath)

	runScripted(t, cfg, &scriptedTest{
		Name:     filepath.Base(script),
		TestFile: script,
		MboxFile: mbox,
	})
}

func runScripted(t testing.TB, cfg ScriptedConfig, test *scriptedTest) {
	t.Helper()

	dir := t.TempDir()
	t.Log("Test temporary directory:", dir)

	if err := os.Mkdir(filepath.Join(dir, "test"), 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(test.TestFile, filepath.Join(dir, "test", test.Name)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(test.MboxFile, filepath.Join(dir, "test", test.Name+".mbox")); err != nil {
		t.Fatal(err)
	}

	srv := cfg.Server(t)

	out := RunRaw(t, cfg.ImaptestPath, &Args{
		Host:   srv.Host,
		Port:   srv.Port,
		User:   srv.Username,
		Pass:   srv.Password,
		Rawlog: cfg.Rawlog,
		Test:   filepath.Join(dir, "test"),
	}, cfg.FailOnStateError)
	outString := string(out)

	t.Log(outString)

	if strings.Contains(outString, "base protocol: 0/0 individual commands failed") &&
		strings.Contains(outString, "extensions: 0/0 individual commands failed") {

		t.Skip("Empty test, probably missing capability")
	}

	if cfg.Rawlog {
		dirContents, err := os.ReadDir(t.ArtifactDir())
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range dirContents {
			if f.IsDir() {
				continue
			}
			if strings.HasPrefix(f.Name(), "rawlog") {
				t.Log(f.Name(), "contents:")
				rawLogBlob, err := os.ReadFile(filepath.Join(t.ArtifactDir(), f.Name()))
				if err != nil {
					t.Fatal(err)
				}
				t.Log(string(rawLogBlob))
			}
		}
	}
}
