package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMain lets the test binary take the place of the command gopher, so that
// tests can run it from a shell.
func TestMain(m *testing.M) {
	if os.Getenv("TEST_AS_GOPHER") != "" {
		main()
	}
	os.Exit(m.Run())
}

var consoleBlock = regexp.MustCompile("(?s)```console\n(.*?)```")

// TestConsoleExamples runs the commands in the documentation. Lines that start
// with "$ " are commands, and what follows is their output.
func TestConsoleExamples(t *testing.T) {
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("there is no shell")
	}
	gopher, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{"README.md", "examples/README.md"} {
		text, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		blocks := consoleBlock.FindAllStringSubmatch(string(text), -1)
		if len(blocks) == 0 {
			t.Errorf("%s has no console examples", file)
		}
		for _, block := range blocks {
			// The commands see the examples, and files that the block shows with cat.
			dir := t.TempDir()
			if err := os.Symlink(filepath.Join(root, "examples"), filepath.Join(dir, "examples")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(gopher, filepath.Join(dir, "gopher")); err != nil {
				t.Fatal(err)
			}
			for _, example := range strings.Split("\n"+block[1], "\n$ ")[1:] {
				command, want, _ := strings.Cut(example, "\n")
				want = strings.TrimSuffix(want, "\n")
				if name, ok := strings.CutPrefix(command, "cat "); ok {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(want+"\n"), 0o600); err != nil {
						t.Fatal(err)
					}
					continue
				}
				cmd := exec.Command(shell, "-c", command)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "TEST_AS_GOPHER=1", "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
				out, _ := cmd.CombinedOutput() // some examples show errors
				if got := strings.TrimSuffix(string(out), "\n"); got != want {
					t.Errorf("%s: %s\ngot:\n%s\nwant:\n%s", file, command, got, want)
				}
			}
		}
	}
}
