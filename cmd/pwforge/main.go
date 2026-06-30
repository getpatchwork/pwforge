// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/alecthomas/kong"
	"github.com/getpatchwork/pwforge/pkg/config"
	"github.com/getpatchwork/pwforge/pkg/log"
	"github.com/getpatchwork/pwforge/pkg/server"

	_ "github.com/getpatchwork/pwforge/pkg/github"
)

var (
	Version string
	Date    string
)

type VersionFlag bool

func (v VersionFlag) BeforeReset(app *kong.Kong, vars kong.Vars) error {
	fmt.Printf("pwforge %s (%s %s %s %s)\n",
		Version, runtime.Version(), runtime.GOARCH, runtime.GOOS, Date)
	app.Exit(0)
	return nil
}

type PrintCfgFlag bool

func (v PrintCfgFlag) BeforeReset(app *kong.Kong, vars kong.Vars) error {
	var cfg config.Config
	app.FatalIfErrorf(config.Generate(&cfg, os.Stdout))
	app.Exit(0)
	return nil
}

type CLI struct {
	config.Config

	ShowVersion VersionFlag  `name:"version" help:"Print pwforge version and exit."`
	PrintConfig PrintCfgFlag `name:"print-config" help:"Print default configuration to stdout and exit."`
}

func main() {
	var cli CLI

	config.Parse(&cli, "Pwforge webhook bridge.")

	if cli.Syslog {
		log.InitSyslog()
	}

	conf := &cli.Config

	err := server.CheckGitCommands(&conf.SMTP)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// Subscribe to signals for graceful shutdown.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	sock, srv, err := server.NewServer(conf)
	if err != nil {
		log.Fatalf("listen: %s", err)
	}

	go func() {
		log.Infof("listening for webhooks on http://%s", conf.Listen)
		err = srv.Serve(sock)
		// dummy signal here in case Serve() failed prematurely
		sig <- syscall.SIGCHLD
	}()

	log.Infof("received signal %v: shutting down...", <-sig)

	e := srv.Shutdown(context.Background())
	srv.StopQueues()

	if errors.Is(err, http.ErrServerClosed) {
		err = e
	}
	if err != nil {
		log.Fatalf("server: %v", err)
	}
}
