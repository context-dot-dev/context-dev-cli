package main

import (
	"context"
	"github.com/context-dot-dev/context-dev-cli/v2/internal/cli"
	"os"
	"os/signal"
	"runtime/debug"
)

var version = "dev"
var oauthClientID string

func main() {
	if info, ok := debug.ReadBuildInfo(); ok && version == "dev" && info.Main.Version != "" && info.Main.Version != "(devel)" {
		version = info.Main.Version
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	exit := cli.Run(ctx, os.Args[1:], version, oauthClientID)
	stop()
	os.Exit(exit)
}
