// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package config

import (
	"net/mail"
	"os"

	"github.com/alecthomas/kong"
	kongtoml "github.com/alecthomas/kong-toml"
)

type Config struct {
	Syslog    bool            `short:"S" help:"Redirect logging to syslog."`
	Listen    string          `name:"listen" help:"HTTP listen address." default:":8080"`
	BaseURL   string          `name:"base-url" help:"Base URL for callbacks."`
	Forge     string          `name:"forge" help:"Forge type." default:"github"`
	QueueSize int             `name:"queue-size" help:"Event queue size." default:"10"`
	Patchwork PatchworkConfig `embed:"" prefix:"patchwork-"`
	GitHub    GitHubConfig    `embed:"" prefix:"github-"`
	SMTP      SMTPConfig      `embed:"" prefix:"smtp-"`
	Git       GitConfig       `embed:"" prefix:"git-"`
	Sync      SyncConfig      `embed:"" prefix:"sync-"`
	Projects  []ProjectConfig `name:"project" help:"Per-project overrides."`

	Path string `kong:"-"`
}

type SyncConfig struct {
	MLToForge bool `name:"ml-to-forge" help:"Create forge PRs from mailing list series." default:"true"`
	ForgeToML bool `name:"forge-to-ml" help:"Send forge PRs as series to the mailing list." default:"true"`
}

type PatchworkConfig struct {
	URL           string `name:"url" help:"Patchwork instance URL."`
	Token         string `name:"token" help:"Patchwork API token."`
	WebhookSecret string `name:"webhook-secret" help:"Patchwork webhook secret."`
	Project       string `name:"project" help:"Patchwork project linkname filter."`
	CacheTTL      int    `name:"cache-ttl" help:"Project cache TTL in seconds." default:"600"`
}

type GitHubConfig struct {
	Token          string `name:"token" help:"GitHub personal access token."`
	AppID          int64  `name:"app-id" help:"GitHub App ID."`
	InstallationID int64  `name:"installation-id" help:"GitHub App installation ID."`
	PrivateKeyFile string `name:"private-key-file" help:"Path to GitHub App private key PEM file."`
	WebhookSecret  string `name:"webhook-secret" help:"GitHub webhook secret."`
	APIURL         string `name:"api-url" help:"GitHub API URL (for GitHub Enterprise)."`
}

type SMTPConfig struct {
	Host       string `name:"host" help:"SMTP server hostname." default:"localhost"`
	Port       int    `name:"port" help:"SMTP server port." default:"587"`
	Encryption string `name:"encryption" help:"SMTP encryption (tls, ssl, none)." default:"tls" enum:"tls,ssl,none"`
	Auth       string `name:"auth" help:"SASL mechanisms (e.g. PLAIN LOGIN), or empty to disable."`
	Username   string `name:"username" help:"SMTP username."`
	Password   string `name:"password" help:"SMTP password."`
	From       string `name:"from" help:"Sender address." default:"Pwforge Bridge <bridge@localhost>"`
	To         string `name:"to" help:"Mailing list address."`
}

func (s *SMTPConfig) ParseFrom() (name, email string) {
	addr, err := mail.ParseAddress(s.From)
	if err != nil {
		return "Pwforge", s.From
	}
	if addr.Name == "" {
		addr.Name = "Pwforge"
	}
	return addr.Name, addr.Address
}

type GitConfig struct {
	MirrorPath    string `name:"mirror-path" help:"Git mirror directory." default:"/var/cache/pwforge"`
	BranchPrefix  string `name:"branch-prefix" help:"Branch prefix for PR branches." default:"pwforge"`
	SubjectPrefix string `name:"subject-prefix" help:"Email subject prefix." default:"PATCH"`
}

type ProjectConfig struct {
	Name          string `name:"name" help:"Patchwork project linkname."`
	Owner         string `name:"owner" help:"Repository owner."`
	Repo          string `name:"repo" help:"Repository name."`
	ForkOwner     string `name:"fork-owner" help:"Fork owner for fork-based workflow."`
	ForkRepo      string `name:"fork-repo" help:"Fork repository name."`
	SubjectPrefix string `name:"subject-prefix" help:"Email subject prefix override."`
}

const commonDescription = `

Configuration is loaded from:

    /etc/pwforge.toml
    pwforge.toml (current directory)
    $PWFORGE_TOML

In that order. Settings from later files override earlier ones. CLI
flags take precedence over any configuration file settings.
`

func (c *Config) FindProject(linkName string) *ProjectConfig {
	for i := range c.Projects {
		if c.Projects[i].Name == linkName {
			return &c.Projects[i]
		}
	}
	return nil
}

func Parse(cfg any, description string) *kong.Context {
	paths := []string{
		"/etc/pwforge.toml",
		"pwforge.toml",
	}
	p := os.Getenv("PWFORGE_TOML")
	if p != "" {
		paths = append(paths, p)
	}

	app, err := kong.New(
		cfg,
		kong.Description(description+commonDescription),
		kong.Configuration(kongtoml.Loader, paths...),
	)
	if err != nil {
		panic(err)
	}

	if bashComplete(app) {
		os.Exit(0)
	}

	ctx, err := app.Parse(os.Args[1:])
	app.FatalIfErrorf(err)
	return ctx
}
