package run

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"
)

const MaxOutput = 1 << 20

type Cmd struct {
	*exec.Cmd
	cancel context.CancelFunc
	once   sync.Once
}

func Command(ctx context.Context, timeout time.Duration, name string, args ...string) *Cmd {
	if timeout <= 0 {
		panic("run.Command: a command needs a deadline")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	cmd := exec.CommandContext(ctx, name, args...)
	group(cmd)
	cmd.WaitDelay = 5 * time.Second
	return &Cmd{Cmd: cmd, cancel: cancel}
}

func (c *Cmd) done() { c.once.Do(c.cancel) }

func (c *Cmd) Run() error {
	defer c.done()
	return c.Cmd.Run()
}

func (c *Cmd) Wait() error {
	defer c.done()
	return c.Cmd.Wait()
}

func (c *Cmd) Start() error {
	if err := c.Cmd.Start(); err != nil {
		c.done()
		return err
	}
	return nil
}

func (c *Cmd) Release() { c.done() }

func (c *Cmd) Output() ([]byte, error) {
	if c.Stdout != nil {
		return nil, errors.New("run: Stdout already set")
	}
	var out, stderr capped
	c.Stdout = &out
	if c.Stderr == nil {
		c.Stderr = &stderr
	}
	err := c.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		exit.Stderr = stderr.Bytes()
	}
	return out.Bytes(), err
}

func (c *Cmd) CombinedOutput() ([]byte, error) {
	if c.Stdout != nil || c.Stderr != nil {
		return nil, errors.New("run: Stdout or Stderr already set")
	}
	var out capped
	c.Stdout, c.Stderr = &out, &out
	err := c.Run()
	return out.Bytes(), err
}

func (c *Cmd) String() string { return fmt.Sprint(c.Cmd) }

type capped struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (c *capped) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if room := MaxOutput - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (c *capped) Bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Clone(c.buf.Bytes())
}

func Process(ctx context.Context, name string, args ...string) *Cmd {
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, name, args...)
	group(cmd)
	cmd.WaitDelay = 5 * time.Second
	return &Cmd{Cmd: cmd, cancel: cancel}
}
