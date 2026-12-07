package main

import "github.com/whisk-run/contract/stub"

type flags struct {
	manifest, listen, api, internal, upstream, as, name, groups, flags, roles, audience    *string
	orgID, appID, databaseURL, directURL, secretsFile, inngestURL, inngestPort, inngestCmd *string
	noInngest, migrate, describe                                                           *bool
}

func options(f flags) stub.Options {
	return stub.Options{
		ManifestPath: *f.manifest,
		Listen:       *f.listen,
		API:          *f.api,
		Internal:     *f.internal,
		Upstream:     *f.upstream,
		As:           *f.as,
		Name:         *f.name,
		Groups:       stub.SplitList(*f.groups),
		Flags:        stub.SplitList(*f.flags),
		Roles:        stub.SplitList(*f.roles),
		Audience:     *f.audience,
		OrgID:        *f.orgID,
		AppID:        *f.appID,
		DatabaseURL:  *f.databaseURL,
		DirectURL:    *f.directURL,
		SecretsFile:  *f.secretsFile,
		InngestURL:   *f.inngestURL,
		InngestPort:  *f.inngestPort,
		InngestCmd:   *f.inngestCmd,
		NoInngest:    *f.noInngest,
		Migrate:      *f.migrate,
	}
}

func chosen(describe bool) func(stub.Options, []string) error {
	if describe {
		return describeEnv
	}
	return serve
}
