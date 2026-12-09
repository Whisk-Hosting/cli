//purity:shell
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/whisk-run/cli/internal/release"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalln("whisk-sign:", err)
	}
}

func run(args []string) error {
	do, err := pick(args, actions{
		keygen:      keygen,
		pubkey:      pubkey,
		verify:      verify,
		sign:        sign,
		sbom:        sbom,
		provenance:  provenance,
		keygenMLDSA: keygenMLDSA,
		pubkeyMLDSA: pubkeyMLDSA,
		signMLDSA:   signMLDSA,
		verifyMLDSA: verifyMLDSA,
	})
	if err != nil {
		return err
	}
	return do()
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
	if program, ok := signedElsewhere(keyPath); ok {
		return signElsewhere(program, file)
	}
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
	return verified(ok)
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
	if program, ok := signedElsewhere(keyPath); ok {
		return signMLDSAElsewhere(program, file)
	}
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
	return os.WriteFile(file, signed(data, line), 0o644)
}

func verifyMLDSA(publicKey, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return release.VerifyMLDSA(publicKey, data)
}
