package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/k0sproject/k0sctl/pkg/apis/k0sctl.k0sproject.io/v1beta1"
	"github.com/urfave/cli/v2"
	"golang.org/x/term"
)

const becomePasswordEnv = "K0SCTL_BECOME_PASSWORD"

var askBecomePassFlag = &cli.BoolFlag{
	Name:  "ask-become-pass",
	Usage: "Ask for the sudo password of the connecting user, the same one is used on every host (non-interactive: set $" + becomePasswordEnv + ")",
}

// readPassword is replaced in tests.
var readPassword = func(ctx context.Context) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", fmt.Errorf("stdin is not a terminal, set %s instead", becomePasswordEnv)
	}
	state, err := term.GetState(fd)
	if err != nil {
		return "", fmt.Errorf("get terminal state: %w", err)
	}

	type result struct {
		password []byte
		err      error
	}
	done := make(chan result, 1)
	fmt.Fprint(os.Stderr, "BECOME password: ")
	defer fmt.Fprintln(os.Stderr)
	go func() {
		password, err := term.ReadPassword(fd)
		done <- result{password, err}
	}()

	select {
	case r := <-done:
		return string(r.password), r.err
	case <-ctx.Done():
		// An interrupt only cancels the context. The read keeps waiting, so
		// it does not get to turn the terminal's echo back on.
		return "", errors.Join(ctx.Err(), term.Restore(fd, state))
	}
}

// setBecomePassword gives the hosts the sudo password from the prompt or the
// environment, if either is in use.
func setBecomePassword(ctx *cli.Context, cfg *v1beta1.Cluster) error {
	password := os.Getenv(becomePasswordEnv)
	if ctx.Bool(askBecomePassFlag.Name) {
		var err error
		if password, err = readPassword(ctx.Context); err != nil {
			return fmt.Errorf("read become password: %w", err)
		}
		if password == "" {
			return errors.New("read become password: the password is empty")
		}
	}
	for _, h := range cfg.Spec.Hosts {
		h.BecomePassword = password
	}
	return nil
}
