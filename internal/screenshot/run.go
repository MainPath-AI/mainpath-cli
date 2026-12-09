package screenshot

import (
	"context"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
)

func runLogged(dir, name string, args ...string) error {
	return executil.RunLogged(context.Background(), name, args, executil.Options{Dir: dir})
}

func runLoggedEnv(dir string, env []string, name string, args ...string) error {
	return executil.RunLogged(context.Background(), name, args, executil.Options{Dir: dir, Env: env})
}
