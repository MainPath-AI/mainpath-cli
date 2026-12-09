package runlocal

import (
	"context"
	"fmt"
	"os"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func runNestJS(ctx context.Context, rctx *repo.Context, opts Options) error {
	cfg := rctx.Config
	if err := bootstrap.EnsureDockerRunning(); err != nil {
		return err
	}
	projectName := cfg.Backend.ProjectName
	output.Info("Current project: %s", projectName)
	output.Info("Stopping previous containers for this project...")
	if err := bootstrap.DockerComposeDown(rctx.Root); err != nil {
		return err
	}
	if err := bootstrap.NPMInstall(rctx.Root, false); err != nil {
		return err
	}
	output.Info("Going to start Docker Services")
	if err := bootstrap.DockerComposeUp(rctx.Root); err != nil {
		return err
	}
	port := cfg.Ports.BackendAPI
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	env := opts.Env
	if env == "" {
		env = "local"
	}
	output.Info("Starting NestJS in development mode (NODE_ENV=%s)", env)
	_ = os.Setenv("NODE_ENV", env)
	_ = os.Setenv("PORT", fmt.Sprintf("%d", port))
	AnnounceWhenListening(rctx, port, "")
	return bootstrap.ExecNPMRun(rctx.Root, "start:dev")
}

func runFastAPI(ctx context.Context, rctx *repo.Context, _ mobile.RunArgs) error {
	cfg := rctx.Config
	if err := bootstrap.EnsureDockerRunning(); err != nil {
		return err
	}
	output.Info("Stopping previous containers...")
	if err := bootstrap.DockerComposeDown(rctx.Root); err != nil {
		return err
	}
	if _, err := os.Stat(fmt.Sprintf("%s/requirements.txt", rctx.Root)); err == nil {
		output.Info("Installing Python dependencies...")
		if err := bootstrap.ExecTool(rctx.Root, "pip", "install", "-r", "requirements.txt"); err != nil {
			return err
		}
	}
	output.Info("Going to start Docker Services")
	if err := bootstrap.DockerComposeUp(rctx.Root); err != nil {
		return err
	}
	port := cfg.Ports.BackendAPI
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	output.Info("Starting FastAPI in development mode")
	AnnounceWhenListening(rctx, port, "")
	return bootstrap.ExecTool(rctx.Root, "uvicorn", "app.main:app", "--reload", "--host", "0.0.0.0", "--port", fmt.Sprintf("%d", port))
}

func runLaravel(ctx context.Context, rctx *repo.Context, _ mobile.RunArgs) error {
	cfg := rctx.Config
	if err := bootstrap.EnsureDockerRunning(); err != nil {
		return err
	}
	if err := bootstrap.DockerComposeDown(rctx.Root); err != nil {
		return err
	}
	if _, err := os.Stat(fmt.Sprintf("%s/composer.json", rctx.Root)); err == nil {
		output.Info("Installing PHP dependencies...")
		if err := bootstrap.ExecTool(rctx.Root, "composer", "install"); err != nil {
			return err
		}
	}
	output.Info("Going to start Docker Services")
	if err := bootstrap.DockerComposeUp(rctx.Root); err != nil {
		return err
	}
	port := cfg.Ports.BackendAPI
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	output.Info("Starting Laravel in development mode")
	AnnounceWhenListening(rctx, port, "")
	return bootstrap.ExecTool(rctx.Root, "php", "artisan", "serve", fmt.Sprintf("--host=0.0.0.0"), fmt.Sprintf("--port=%d", port))
}
