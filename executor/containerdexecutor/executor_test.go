package containerdexecutor

import (
	"context"
	"testing"

	"github.com/containerd/containerd"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/stretchr/testify/require"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if containerd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
	}{
		{name: "parent", id: "../escape"},
		{name: "nested_parent", id: "a/../../escape"},
		{name: "windows_parent", id: "..\\escape"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := &containerdExecutor{
				root:    t.TempDir(),
				running: make(map[string]*containerState),
			}
			_, err := w.Run(context.TODO(), tc.id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
			require.Error(t, err)
			require.Contains(t, err.Error(), "invalid container id")
			require.Empty(t, w.running)
		})
	}
}
