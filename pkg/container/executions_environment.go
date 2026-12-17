package container

import (
	"context"

	"github.com/nektos/act/pkg/common"
)

type ExecutionsEnvironment interface {
	Container
	ToContainerPath(string) string
	GetActPath() string
	GetPathVariableName() string
	DefaultPathVariable() string
	JoinPathVariable(...string) string
	GetRunnerContext(ctx context.Context) map[string]interface{}
	// On windows PATH and Path are the same key
	IsEnvironmentCaseInsensitive() bool
}

// CmdLineExecutor runs a command given both as arguments and as the original command line
// (on Windows the command line keeps the quoting the shell expects).
type CmdLineExecutor interface {
	ExecWithCmdLine(command []string, cmdline string, env map[string]string, user, workdir string) common.Executor
}

// ShellChooser picks the default shell of `run` steps that set none (an environment provided by the caller,
// see runner.Config.JobEnvironment, knows what it has installed; act cannot look it up on its own machine).
type ShellChooser interface {
	DefaultShell(ctx context.Context, env map[string]string) string
}
