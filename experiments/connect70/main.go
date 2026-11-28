// Command connect70 keeps many NetherNet connections open to one server over
// HTTP signaling. Each worker dials, and when the server closes its connection
// it reports the moment and immediately dials again, so the test holds a steady
// number of connections until it is stopped. It is a throwaway soak test.
//
//	go run ./experiments/connect70 [-n 70] [-for 0] [-timeout 30s] [-backoff 1s] <url>
//
// -for is the total run time (0 = run until Ctrl+C). -backoff is how long a
// worker waits before retrying after a failed dial; a server-closed connection
// is always reopened immediately.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/helix-bedrock/nethernet"
	"github.com/helix-bedrock/nethernet/endpoint"
)

func main() {
	count := flag.Int("n", 70, "number of connections to hold open")
	runFor := flag.Duration("for", 0, "total run time (0 = until Ctrl+C)")
	timeout := flag.Duration("timeout", 30*time.Second, "dial timeout per connection")
	backoff := flag.Duration("backoff", time.Second, "wait before retrying after a failed dial")
	flag.Parse()

	address := flag.Arg(0)
	if address == "" {
		fmt.Fprintln(os.Stderr, "usage: connect70 [-n 70] [-for 0] [-timeout 30s] [-backoff 1s] <url>")
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if *runFor > 0 {
		ctx, cancel = context.WithTimeout(ctx, *runFor)
		defer cancel()
	}

	var open, dials, reconnects, failures atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for i := range *count {
		wg.Go(func() {
			for ctx.Err() == nil {
				dials.Add(1)
				dialCtx, cancelDial := context.WithTimeout(ctx, *timeout)
				// Each connection gets its own client, so its own network ID.
				conn, err := nethernet.Dialer{DisableTrickleICE: true}.DialContext(dialCtx, address, endpoint.NewClient())
				cancelDial()
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					failures.Add(1)
					fmt.Printf("#%d dial failed after %v: %v\n", i, time.Since(start).Round(time.Millisecond), err)
					select {
					case <-ctx.Done():
						return
					case <-time.After(*backoff):
						continue
					}
				}

				fmt.Printf("#%d connected after %v (%d open)\n", i, time.Since(start).Round(time.Millisecond), open.Add(1))
				select {
				case <-ctx.Done():
					_ = conn.Close()
					open.Add(-1)
					return
				case <-conn.Context().Done():
					// The server closed the connection: report when, then reopen at once.
					fmt.Printf("#%d closed by server after %v: %v (reopening)\n",
						i, time.Since(start).Round(time.Millisecond), context.Cause(conn.Context()))
					_ = conn.Close()
					open.Add(-1)
					reconnects.Add(1)
				}
			}
		})
	}
	wg.Wait()
	fmt.Printf("done: %d dials, %d reconnects, %d dial failures, %v\n",
		dials.Load(), reconnects.Load(), failures.Load(), time.Since(start).Round(time.Millisecond))
}
