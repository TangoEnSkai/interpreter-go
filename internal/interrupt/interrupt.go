// Package interrupt lets the user stop a running program with Ctrl-C.
package interrupt

import (
	"os"
	"os/signal"
)

// Watch calls stop when the user presses Ctrl-C, instead of ending the process.
// That works once: if the program does not stop, the next Ctrl-C does end the
// process. The caller has to call release when the program is over. After that,
// stop is not called anymore.
func Watch(stop func()) (release func()) {
	signals := make(chan os.Signal, 1)
	over, finished := make(chan struct{}), make(chan struct{})
	signal.Notify(signals, os.Interrupt)
	go func() {
		defer close(finished)
		select {
		case <-signals:
			signal.Stop(signals)
			stop()
		case <-over:
		}
	}()
	return func() {
		signal.Stop(signals)
		close(over)
		<-finished
	}
}
