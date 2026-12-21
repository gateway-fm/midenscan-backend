package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"github.com/gateway-fm/midenscan-backend/internal/di"
)

const (
	successExitCode = 0
	failExitCode    = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	defer func() {
		if r := recover(); r != nil {
			_, err := fmt.Fprintf(os.Stderr, "panic: %v\n", r)
			if err != nil {
				panic(err)
			}
			debug.PrintStack()
			os.Exit(failExitCode)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	c := di.NewContainer(ctx)
	defer c.Close(ctx)

	logger := c.GetLogger()
	logger.InfoCtx(ctx, "running application...")

	<-ctx.Done()

	logger.InfoCtx(ctx, "shutdown signal received, stopping accepting new connections")
	c.StopAcceptingConnections()

	time.Sleep(c.GetConfig().GraceTimeout)

	return successExitCode
}
