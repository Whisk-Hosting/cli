package whisk

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

func platformStore(goos string) bool {
	return goos == "windows" || goos == "darwin" || goos == "ios"
}

func extraRoots(goos string, getenv func(string) string, system func() (*x509.CertPool, error),
	readFile func(string) ([]byte, error), readDir func(string) ([]os.DirEntry, error)) *x509.CertPool {
	file, dirs := getenv("SSL_CERT_FILE"), getenv("SSL_CERT_DIR")
	if !platformStore(goos) || (file == "" && dirs == "") {
		return nil
	}
	pool, err := system()
	if err != nil || pool == nil {
		return nil
	}
	add := func(path string) {
		if pem, err := readFile(path); err == nil {
			pool.AppendCertsFromPEM(pem)
		}
	}
	if file != "" {
		add(file)
	}
	for _, dir := range filepath.SplitList(dirs) {
		entries, _ := readDir(dir)
		for _, e := range entries {
			if !e.IsDir() {
				add(filepath.Join(dir, e.Name()))
			}
		}
	}
	return pool
}

func TrustSystemStoreToo() {
	file, dirs := os.Getenv("SSL_CERT_FILE"), os.Getenv("SSL_CERT_DIR")
	getenv := func(k string) string { return map[string]string{"SSL_CERT_FILE": file, "SSL_CERT_DIR": dirs}[k] }
	system := func() (*x509.CertPool, error) {
		_ = os.Unsetenv("SSL_CERT_FILE")
		_ = os.Unsetenv("SSL_CERT_DIR")
		defer restoreEnv("SSL_CERT_FILE", file)
		defer restoreEnv("SSL_CERT_DIR", dirs)
		return x509.SystemCertPool()
	}
	pool := extraRoots(runtime.GOOS, getenv, system, os.ReadFile, os.ReadDir)
	t, ok := http.DefaultTransport.(*http.Transport)
	if pool == nil || !ok {
		return
	}
	if t.TLSClientConfig == nil {
		t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	t.TLSClientConfig.RootCAs = pool
}

func restoreEnv(key, value string) {
	if value != "" {
		_ = os.Setenv(key, value)
	}
}
