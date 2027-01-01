package interrupt

import (
	"os"
	"testing"
	"time"
)

func press(t *testing.T) {
	t.Helper()
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Signal(os.Interrupt); err != nil {
		t.Skip("cannot send the signal: ", err) // on Windows
	}
}

func TestWatch(t *testing.T) {
	for range 3 {
		stopped := make(chan struct{})
		release := Watch(func() { close(stopped) })
		press(t)
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			t.Fatal("stop was not called")
		}
		release()
	}
}

func TestRelease(t *testing.T) {
	called := false
	release := Watch(func() { called = true })
	release()
	if called {
		t.Error("stop was called without Ctrl-C")
	}
}
