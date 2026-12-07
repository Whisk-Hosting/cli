//purity:shell
package shell

import "os"

type Env interface {
	Getenv(key string) string
	LookupEnv(key string) (string, bool)
}

type systemEnv struct{}

func (systemEnv) Getenv(key string) string { return os.Getenv(key) }

func (systemEnv) LookupEnv(key string) (string, bool) { return os.LookupEnv(key) }

func SystemEnv() Env { return systemEnv{} }
