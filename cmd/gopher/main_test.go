package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := write("good.gopher", "puts(\"hi\")\n1 + 1\n")
	syntax := write("syntax.gopher", "let 1\nlet 2\n")
	runtime := write("runtime.gopher", "puts(1)\nputs(1 / 0)\n")
	undefined := write("undefined.gopher", "puts(1)\nlet f = fn(x) { if (x) { typo } else { xx } }\n")
	missing := filepath.Join(dir, "missing.gopher")

	tests := []struct {
		name           string
		args           []string
		stdin          string
		interactive    bool
		status         int
		stdout, stderr string // stderr only has to contain the text
	}{
		{name: "file", args: []string{good}, stdout: "hi\n"},
		{name: "code", args: []string{"-e", `puts("x"); "a" + "b"`}, stdout: "x\n\"ab\"\n"},
		{name: "code without value", args: []string{"-e", "let x = 1"}},
		{name: "empty code", args: []string{"-e", ""}},
		{name: "pipe", stdin: "puts(1 + 2)", stdout: "3\n"},
		{name: "dash", args: []string{"-"}, stdin: "puts(1 + 2)", stdout: "3\n"},
		{name: "prompt", stdin: "1 + 2\n", interactive: true, stdout: "ʕ◔ϖ◔ʔ >> 3\nʕ◔ϖ◔ʔ >> \n"},
		{name: "help", args: []string{"-h"}, stderr: "usage: gopher"},

		{name: "syntax errors", args: []string{syntax}, status: exitError,
			stderr: syntax + ":1:5: expected identifier, found 1\n    1 | let 1\n      |     ^\n" + syntax + ":2:5: expected identifier, found 2\n"},
		{name: "runtime error after output", args: []string{runtime}, status: exitError, stdout: "1\n",
			stderr: runtime + ":2:8: division by zero\n"},
		{name: "undefined names", args: []string{undefined}, status: exitError,
			stderr: undefined + ":2:26: undefined name typo\n    2 | let f = fn(x) { if (x) { typo } else { xx } }\n" +
				"      |                          ^\n" + undefined + ":2:40: undefined name xx\n"},
		{name: "many undefined names", args: []string{"-e", strings.Repeat("x;", 100)}, status: exitError,
			stderr: "-e:1:19: undefined name x\n"},
		{name: "name used too early", args: []string{"-e", "puts(x); let x = 1"}, status: exitError, stderr: "-e:1:6: undefined name x\n"},
		{name: "names defined later at the prompt", stdin: "let f = fn() { g() }\nlet g = fn() { 1 }\nf()\n", interactive: true,
			stdout: "ʕ◔ϖ◔ʔ >> ʕ◔ϖ◔ʔ >> ʕ◔ϖ◔ʔ >> 1\nʕ◔ϖ◔ʔ >> \n"},
		{name: "error in code", args: []string{"-e", "1 / 0"}, status: exitError, stderr: "-e:1:3: division by zero\n"},
		{name: "error in a function", args: []string{"-e", "let f = fn() { 1 / 0 }; f()"}, status: exitError,
			stderr: "      |                  ^\n-e:1:26: note: 'f' was called here\n"},
		{name: "error in pipe", stdin: "(", status: exitError, stderr: "stdin:1:2: expected an expression"},

		{name: "missing file", args: []string{missing}, status: exitUsage, stderr: "missing.gopher"},
		{name: "two files", args: []string{good, good}, status: exitUsage, stderr: "usage: gopher"},
		{name: "code and file", args: []string{"-e", "1", good}, status: exitUsage, stderr: "usage: gopher"},
		{name: "unknown flag", args: []string{"-x"}, status: exitUsage, stderr: "usage: gopher"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			status := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr, tt.interactive)
			if status != tt.status {
				t.Errorf("exit status = %d, want %d", status, tt.status)
			}
			if stdout.String() != tt.stdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.stdout)
			}
			if !strings.Contains(stderr.String(), tt.stderr) || tt.stderr == "" && stderr.Len() > 0 {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.stderr)
			}
		})
	}
}

// pressingWriter presses Ctrl-C when the program prints something for the first time.
type pressingWriter struct {
	strings.Builder
	t       *testing.T
	pressed bool
}

func (w *pressingWriter) Write(p []byte) (int, error) {
	if !w.pressed {
		w.pressed = true
		process, err := os.FindProcess(os.Getpid())
		if err == nil {
			err = process.Signal(os.Interrupt)
		}
		if err != nil {
			w.t.Skip("cannot send the signal: ", err) // on Windows
		}
	}
	return w.Builder.Write(p)
}

const endless = "let f = fn(n) { if (n < 2) { n } else { f(n - 1) + f(n - 2) } }"

func TestCtrlC(t *testing.T) {
	// The long line does not fit into the buffer of the output, so it is written
	// while the program is running. The short one is still in the buffer.
	long := strings.Repeat("x", 10_000)
	stdout, stderr := &pressingWriter{t: t}, &strings.Builder{}
	status := run([]string{"-e", endless + "; puts(\"" + long + "\", \"short\"); f(100)"}, strings.NewReader(""), stdout, stderr, false)
	if status != exitInterrupted {
		t.Errorf("exit status = %d, want %d", status, exitInterrupted)
	}
	if want := long + "\nshort\n"; stdout.String() != want {
		t.Errorf("printed %d characters, want %d", stdout.Len(), len(want))
	}
	if !strings.Contains(stderr.String(), ": interrupted\n") {
		t.Errorf("stderr = %q, want it to say that the program was interrupted", stderr)
	}
}
