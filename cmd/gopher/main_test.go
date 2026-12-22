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
	runtime := write("runtime.gopher", "puts(1)\nputs(x)\n")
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
			stderr: syntax + ":1:5: expected identifier, found 1\n" + syntax + ":2:5: expected identifier, found 2\n"},
		{name: "runtime error after output", args: []string{runtime}, status: exitError, stdout: "1\n",
			stderr: runtime + ":2:6: undefined name x\n"},
		{name: "error in code", args: []string{"-e", "1 / 0"}, status: exitError, stderr: "-e:1:3: division by zero\n"},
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
