// whisk-sign is the release signing tool `make cli-dist` and `make release-key` run: it makes
// an Ed25519 and an ML-DSA-65 key pair, signs SHA256SUMS with both, and writes the release's SBOM and signed
// provenance (CLI.md §2). Not shipped to users.
package main

import (
	"fmt"
	"os"

	"github.com/whisk-run/cli/internal/release"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "whisk-sign:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 2 && args[0] == "keygen":
		return keygen(args[1])
	case len(args) == 2 && args[0] == "pubkey":
		return pubkey(args[1])
	case len(args) == 4 && args[0] == "verify":
		return verify(args[1], args[2], args[3])
	case len(args) == 3 && args[0] == "sign":
		return sign(args[1], args[2])
	case len(args) == 4 && args[0] == "sbom":
		return sbom(args[1], args[2], args[3])
	case len(args) == 5 && args[0] == "provenance":
		return provenance(args[1], args[2], args[3], args[4])
	case len(args) == 2 && args[0] == "keygen-mldsa":
		return keygenMLDSA(args[1])
	case len(args) == 2 && args[0] == "pubkey-mldsa":
		return pubkeyMLDSA(args[1])
	case len(args) == 3 && args[0] == "sign-mldsa":
		return signMLDSA(args[1], args[2])
	case len(args) == 3 && args[0] == "verify-mldsa":
		return verifyMLDSA(args[1], args[2])
	}
	return fmt.Errorf("usage: whisk-sign keygen <key file> | whisk-sign pubkey <key file> | whisk-sign sign <key file> <file to sign> | whisk-sign verify <public key> <file> <signature file> | whisk-sign sbom <dist dir> <version> <released> | whisk-sign provenance <key file> <dist dir> <version> <released> | whisk-sign keygen-mldsa <key file> | whisk-sign pubkey-mldsa <key file> | whisk-sign sign-mldsa <key file> <SHA256SUMS> | whisk-sign verify-mldsa <public key> <SHA256SUMS>")
}

// keygen writes the private key to path (mode 0600, refusing to overwrite) and prints the
// public key to paste into cli/whisk/release_pubkey.go.
func keygen(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists; remove it first if you mean to rotate the key", path)
	}
	kp, err := release.GenerateKey()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(kp.Private+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Printf("private key written to %s (keep it out of the repository)\n", path)
	fmt.Printf("public key, paste into cli/whisk/release_pubkey.go as ReleasePublicKey:\n%s\n", kp.Public)
	return nil
}

// pubkey prints the public half of the key in the file, the value release_pubkey.go holds.
func pubkey(keyPath string) error {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	pub, err := release.PublicKey(string(key))
	if err != nil {
		return err
	}
	fmt.Println(pub)
	return nil
}

// sign prints the detached signature of the file, the content of SHA256SUMS.sig.
func sign(keyPath, file string) error {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := release.Sign(string(key), data)
	if err != nil {
		return err
	}
	fmt.Println(sig)
	return nil
}

// verify checks a signature file against the public key exactly as whisk update will, so a
// release whose embedded key or signature is wrong fails at build time instead of on users.
func verify(publicKey, file, sigFile string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(sigFile)
	if err != nil {
		return err
	}
	ok, err := release.Verify(publicKey, data, string(sig))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no public key given")
	}
	return nil
}

// keygenMLDSA writes an ML-DSA-65 seed to path (mode 0600, refusing to overwrite) and prints the
// public key to pin as ReleasePublicKeyMLDSA.
func keygenMLDSA(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s exists; remove it first if you mean to rotate the key", path)
	}
	kp, err := release.GenerateMLDSAKey()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(kp.Private+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Printf("private key written to %s (keep it out of the repository)\n", path)
	fmt.Printf("public key, paste into cli/whisk/release_pubkey.go as ReleasePublicKeyMLDSA:\n%s\n", kp.Public)
	return nil
}

// pubkeyMLDSA prints the public half of the ML-DSA key in the file.
func pubkeyMLDSA(keyPath string) error {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	pub, err := release.PublicKeyMLDSA(string(key))
	if err != nil {
		return err
	}
	fmt.Println(pub)
	return nil
}

// signMLDSA appends the ML-DSA signature line to SHA256SUMS, before its Ed25519 signature is made.
func signMLDSA(keyPath, file string) error {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	line, err := release.SignMLDSA(string(key), data)
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(data, line...), 0o644)
}

// verifyMLDSA checks SHA256SUMS's ML-DSA line exactly as whisk update will.
func verifyMLDSA(publicKey, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return release.VerifyMLDSA(publicKey, data)
}
