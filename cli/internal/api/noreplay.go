package api

import "github.com/whisk-run/contract/routes"

func NoReplay(path string) bool { return routes.NoReplay(path) }
