// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/getpatchwork/pwforge/pkg/config"
	"github.com/getpatchwork/pwforge/pkg/log"
	"github.com/getpatchwork/pwforge/pkg/server"

	_ "github.com/getpatchwork/pwforge/pkg/github"
)

func main() {
	var conf config.Config

	config.Parse(&conf, "Pwforge webhook bridge.")

	if conf.Syslog {
		log.InitSyslog()
	}

	err := server.CheckGitCommands(&conf.SMTP)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// Subscribe to signals for graceful shutdown.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	sock, srv, err := server.NewServer(&conf)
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
