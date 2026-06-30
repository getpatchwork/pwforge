// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package main

import (
	"context"
	"errors"
	"flag"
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
	var configPath string
	var syslog bool
	flag.StringVar(&configPath, "config", "/etc/pwforge/config.ini", "path to config file")
	flag.BoolVar(&syslog, "syslog", false, "log to syslog")
	flag.Parse()

	if syslog {
		log.InitSyslog()
	}

	conf, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	err = server.CheckGitCommands(&conf.SMTP)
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
