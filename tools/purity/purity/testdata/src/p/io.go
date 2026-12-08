//purity:shell

package p

import (
	"bytes"
	"os"
	"os/exec"
	"time"
)

func Save(path string, b []byte) error { // want Save:"does I/O"
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return err
	}
	return nil
}

func Run(path string) error { // want Run:"does I/O"
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return Save(path+".bak", b)
}

func Stamp(path string) error { // want Stamp:"reads the clock" "PURE_SHELL_DECIDES: Stamp is in a shell file and decides on line 28"
	if time.Now().Hour() > 12 {
		return Save(path, nil)
	}
	return nil
}

func Copy(dst *os.File, path string) error { // want Copy:"does I/O"
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = dst.Write(b) // want "PURE_MUTATION: reassigns err"
	return err
}

func Fill(path string) ([]byte, error) { // want Fill:"does I/O"
	buf := &bytes.Buffer{}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	if _, err := buf.ReadFrom(f); err != nil { // want "PURE_MUTATION: buf.ReadFrom changes buf"
		return nil, err
	}
	return buf.Bytes(), f.Close()
}

func Git() ([]byte, error) { return exec.Command("git", "status").Output() } // want Git:"does I/O"

func Through(b *bytes.Buffer) *bytes.Buffer { return b } // want Through:"pure"

func Again(path string) ([]byte, error) { // want Again:"does I/O"
	buf := &bytes.Buffer{}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	_, rerr := Through(buf).ReadFrom(f) // want "PURE_MUTATION: Through\\(…\\).ReadFrom changes Through\\(…\\)"
	return buf.Bytes(), rerr
}

type Server struct{ Name string }

func Wire(s *Server, path string) error { // want Wire:"does I/O"
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s.Name = string(b)
	return nil
}

func Made(path string) (*Server, error) { // want Made:"does I/O"
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &Server{}
	s.Name = string(b) // want "PURE_MUTATION: writes into s.Name"
	return s, nil
}
