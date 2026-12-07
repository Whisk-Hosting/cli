//purity:shell

package config

import (
	"os"
	"path/filepath"

	"github.com/whisk-run/cli/internal/safefile"
)

func Dir(getenv func(string) string) string {
	userConfig, userConfigErr := os.UserConfigDir()
	home, _ := os.UserHomeDir()
	return configDir(getenv("XDG_CONFIG_HOME"), userConfig, userConfigErr, home)
}

func Load(dir string) (Config, error) {
	path := filepath.Join(dir, "config.json")
	src, err := os.ReadFile(path)
	return parseConfig(path, src, err)
}

func Save(dir string, cfg Config) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return safefile.WriteFile(filepath.Join(dir, "config.json"), encodeConfig(cfg), 0o600)
}
