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

func verifyMLDSA(publicKey, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return release.VerifyMLDSA(publicKey, data)
}
