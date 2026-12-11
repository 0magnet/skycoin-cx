// Command cxos serves the CX process server of t12-cx-runtime-cxos over
// HTTP. Each task it starts runs in a child of this same binary.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	cxos "github.com/skycoin/skycoin-cx/t12-cx-runtime-cxos/t12-cx-runtime-cxos"
)

func main() {
	if code, child := cxos.TaskChildRun(os.Args[1:]); child {
		os.Exit(code)
	}
	address := flag.String("address", "127.0.0.1:7480", "address the HTTP API listens on")
	outputLimitBytes := flag.Int("output-limit-bytes", 1<<20, "bytes of stdout and of stderr each task keeps")
	flag.Parse()
	server, err := cxos.TaskServerNew(cxos.TaskServerOptions{TaskServerOptionsOutputLimitBytes: *outputLimitBytes})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	httpServer := &http.Server{Addr: *address, Handler: server, ReadHeaderTimeout: 10 * time.Second}
	interrupt, interruptStop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer interruptStop()
	go func() {
		<-interrupt.Done()
		closeContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Close(closeContext); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: stopping the tasks:", err)
		}
		if err := httpServer.Shutdown(closeContext); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: closing the HTTP server:", err)
		}
	}()
	fmt.Fprintln(os.Stderr, "cxos: serving on", *address)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
