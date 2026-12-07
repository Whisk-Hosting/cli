//purity:shell
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/whisk-run/contract/stub"
)

func main() {
	f := declareFlags(stub.Defaults, os.Getenv("DATABASE_URL"))
	flag.Parse()
	if err := chosen(*f.describe)(options(f), flag.Args()); err != nil {
		_, _ = os.Stderr.WriteString("stub: " + err.Error() + "\n")
		os.Exit(1)
	}
}

func describeEnv(o stub.Options, _ []string) error {
	env, err := stub.Env(o)
	if err != nil {
		return err
	}
	for _, kv := range env {
		fmt.Println(kv)
	}
	return nil
}

func serve(o stub.Options, appCmd []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return stub.Run(ctx, o, appCmd)
}

func declareFlags(d stub.Options, databaseURL string) flags {
	return flags{
		manifest:    flag.String("manifest", d.ManifestPath, "path to the manifest"),
		listen:      flag.String("listen", d.Listen, "edge listener: the app hostname"),
		api:         flag.String("api", d.API, "api listener: queue, approvals, webhooks, inngest proxy"),
		internal:    flag.String("internal", d.Internal, "internal listener: platform deliveries with service identity"),
		upstream:    flag.String("upstream", d.Upstream, "where the app listens"),
		as:          flag.String("as", "", "sign in as this email (team identity); absent means nobody can sign in"),
		name:        flag.String("name", "", "display name for --as"),
		groups:      flag.String("groups", "", "comma-separated groups for --as"),
		flags:       flag.String("flags", "", "comma-separated feature flags whisk.yaml declares, on for every request"),
		roles:       flag.String("roles", "owner", "comma-separated org roles for --as"),
		audience:    flag.String("audience", d.Audience, "team or customer"),
		orgID:       flag.String("org-id", "", "org ULID (generated when empty)"),
		appID:       flag.String("app-id", "", "app ULID (generated when empty)"),
		databaseURL: flag.String("database-url", databaseURL, "DATABASE_URL for the app; required unless database: none"),
		directURL:   flag.String("direct-url", "", "a session connection, DATABASE_URL for a Promoted app's workers with database: direct"),
		secretsFile: flag.String("secrets-file", d.SecretsFile, "NAME=value lines for declared secrets (git-ignored)"),
		inngestURL:  flag.String("inngest", "", "URL of a running Inngest dev server; empty starts one"),
		inngestPort: flag.String("inngest-port", d.InngestPort, "port for the dev server the stub starts"),
		inngestCmd:  flag.String("inngest-cmd", d.InngestCmd, "command that runs the Inngest CLI"),
		noInngest:   flag.Bool("no-inngest", false, "run without a workflow engine"),
		migrate:     flag.Bool("migrate", true, "run the manifest's migrate command before starting the app"),
		describe:    flag.Bool("describe", false, "print the environment the app would receive and exit"),
	}
}
