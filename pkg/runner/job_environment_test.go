package runner

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nektos/act/pkg/common"
	"github.com/nektos/act/pkg/container"
)

// callerEnvironment is an environment provided through Config.JobEnvironment: here the host environment in a temporary
// directory, standing in for e.g. a virtual machine. It picks its own default shell and records what was run.
type callerEnvironment struct {
	*container.HostEnvironment
	created, removed *atomic.Int32
	shell            string
}

func (e *callerEnvironment) DefaultShell(_ context.Context, _ map[string]string) string { return e.shell }

// UpdateFromImageEnv gives the environment's own variables (here the host's), without overriding the job's.
func (e *callerEnvironment) UpdateFromImageEnv(env *map[string]string) common.Executor {
	return func(_ context.Context) error {
		for _, kv := range os.Environ() {
			if k, v, ok := strings.Cut(kv, "="); ok {
				if _, set := (*env)[k]; !set {
					(*env)[k] = v
				}
			}
		}
		return nil
	}
}

func (e *callerEnvironment) Remove() common.Executor {
	return func(ctx context.Context) error {
		e.removed.Add(1)
		return e.HostEnvironment.Remove()(ctx)
	}
}

func TestRunEventJobEnvironment(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	shell := "bash"
	// the platforms map to Docker images: the caller's environment is used anyway
	platforms := map[string]string{"ubuntu-latest": "node:16-buster-slim", "windows-latest": "mcr.microsoft.com/windows/servercore"}
	tables := []TestJobFileInfo{
		{workdir, "commands", "push", "", platforms, secrets},
		{workdir, "outputs", "push", "", platforms, secrets},
		{workdir, "steps-context/outcome", "push", "", platforms, secrets},
		{workdir, "fail", "push", "exit with `FAILURE`: 1", platforms, secrets},
	}
	if runtime.GOOS == "windows" {
		shell = "pwsh"
		tables = []TestJobFileInfo{
			{workdir, "windows-prepend-path", "push", "", platforms, secrets},
			{workdir, "windows-add-env", "push", "", platforms, secrets},
			{workdir, "windows-shell-cmd", "push", "", platforms, secrets},
		}
	}
	for _, table := range tables {
		t.Run(table.workflowPath, func(t *testing.T) {
			var created, removed atomic.Int32
			dir := t.TempDir()
			cfg := &Config{
				JobEnvironment: func(_ context.Context, stdout io.Writer) (container.ExecutionsEnvironment, error) {
					created.Add(1)
					for _, d := range []string{"act", "hostexecutor", "tmp"} {
						if err := os.MkdirAll(filepath.Join(dir, d), 0o777); err != nil {
							return nil, err
						}
					}
					return &callerEnvironment{
						HostEnvironment: &container.HostEnvironment{
							Path:      filepath.Join(dir, "hostexecutor"),
							TmpDir:    filepath.Join(dir, "tmp"),
							ToolCache: filepath.Join(dir, "tool_cache"),
							Workdir:   workdir,
							ActPath:   filepath.Join(dir, "act"),
							CleanUp:   func() {},
							StdOut:    stdout,
						},
						created: &created, removed: &removed, shell: shell,
					}, nil
				},
			}
			table.runTest(context.Background(), t, cfg)
			assert.Positive(t, created.Load(), "the caller's environment was not used")
			assert.Equal(t, created.Load(), removed.Load(), "every environment is removed after its job")
		})
	}
}
