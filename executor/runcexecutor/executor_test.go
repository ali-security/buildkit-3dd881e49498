//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/moby/buildkit/solver/pb"
	"github.com/moby/buildkit/util/network"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &runcExecutor{
		root:             filepath.Join(t.TempDir(), "executor"),
		networkProviders: map[pb.NetMode]network.Provider{},
		running:          make(map[string]chan error),
	}
	require.NoError(t, os.MkdirAll(w.root, 0o711))

	for _, id := range []string{"../escape", "../../escape", "abc/../../escape", ".."} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id")

		// the bundle directory must never be created outside of the executor root
		_, err = os.Lstat(filepath.Join(w.root, "..", "escape"))
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	require.Empty(t, w.running)
}
