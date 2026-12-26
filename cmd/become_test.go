package cmd

import (
	"context"
	"flag"
	"testing"

	"github.com/k0sproject/k0sctl/pkg/apis/k0sctl.k0sproject.io/v1beta1"
	"github.com/k0sproject/k0sctl/pkg/apis/k0sctl.k0sproject.io/v1beta1/cluster"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
	"gopkg.in/yaml.v2"
)

func TestSetBecomePassword(t *testing.T) {
	run := func(t *testing.T, ask bool, env, typed string) (*v1beta1.Cluster, error) {
		t.Helper()
		t.Setenv(becomePasswordEnv, env)
		orig := readPassword
		t.Cleanup(func() { readPassword = orig })
		readPassword = func(context.Context) (string, error) {
			require.True(t, ask, "asked for a password without the flag")
			return typed, nil
		}
		set := flag.NewFlagSet("test", flag.ContinueOnError)
		set.Bool(askBecomePassFlag.Name, ask, "")
		cfg := &v1beta1.Cluster{Spec: &cluster.Spec{Hosts: cluster.Hosts{{Role: "controller"}, {Role: "worker"}}}}
		return cfg, setBecomePassword(cli.NewContext(cli.NewApp(), set, nil), cfg)
	}

	for name, tc := range map[string]struct {
		ask              bool
		env, typed, want string
	}{
		"not in use":                       {},
		"from environment":                 {env: "fromenv", want: "fromenv"},
		"from prompt":                      {ask: true, typed: "typed", want: "typed"},
		"prompt wins over the environment": {ask: true, env: "fromenv", typed: "typed", want: "typed"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := run(t, tc.ask, tc.env, tc.typed)
			require.NoError(t, err)
			for _, h := range cfg.Spec.Hosts {
				require.Equal(t, tc.want, h.BecomePassword)
			}
			if tc.want != "" {
				out, err := yaml.Marshal(cfg.Spec.Hosts[0])
				require.NoError(t, err)
				require.NotContains(t, string(out), tc.want)
			}
		})
	}

	t.Run("empty prompt", func(t *testing.T) {
		_, err := run(t, true, "", "")
		require.ErrorContains(t, err, "empty")
	})
}
