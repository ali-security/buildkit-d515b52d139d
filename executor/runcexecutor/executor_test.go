//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
	}{
		{name: "parent", id: "../escape"},
		{name: "nested_parent", id: "a/../../escape"},
		{name: "absolute", id: "/escape"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			root := filepath.Join(base, "root")
			require.NoError(t, os.Mkdir(root, 0o700))

			w := &runcExecutor{
				root:    root,
				running: make(map[string]chan error),
			}
			_, err := w.Run(context.TODO(), tc.id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
			require.Error(t, err)
			require.Contains(t, err.Error(), "invalid container id")
			require.Empty(t, w.running)

			_, err = os.Stat(filepath.Join(base, "escape"))
			require.True(t, os.IsNotExist(err), "bundle must not be created outside of the executor root")
		})
	}
}
