package cmd

import (
	"context"
	"os"

	"golang.org/x/term"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/runlocal"
)

func newRunLocalCmd() *cobra.Command {
	var variationID string
	var envName string
	var readyToken string
	var startFeedback bool

	cmd := &cobra.Command{
		Use:     "run-local [target] [device]",
		Aliases: []string{"run"},
		Short:   "Start the local development server for the current repository",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			configureRunLocalHelp(cmd, rctx)

			ensureCurrentCLI()
			defaultWebPreview := false
			_, manual := runlocal.ManualRunMessage(rctx.Config)
			if len(args) == 0 && rctx.Config.Category == "apps" && !manual {
				args, defaultWebPreview, err = runlocal.SelectDefaultAppTarget(
					rctx.Config, os.Stdin, os.Stderr, term.IsTerminal(int(os.Stdin.Fd())),
				)
				if err != nil {
					return err
				}
			}
			runArgs, err := runlocal.ParseRunLocalArgs(rctx.Config, args)
			if err != nil {
				output.Die(1, "%s", err.Error())
			}
			runArgs.VariationID = variationID
			return runlocal.Run(context.Background(), rctx, runlocal.Options{
				Args:              runArgs,
				Env:               envName,
				ReadyToken:        readyToken,
				DefaultWebPreview: defaultWebPreview,
				Feedback:          startFeedback,
			})
		},
	}

	cmd.Flags().StringVarP(&variationID, "variation", "v", "", "Whitelabel variation id")
	cmd.Flags().StringVar(&envName, "env", "local", "Environment stage for env/*.env files (default local)")
	cmd.Flags().StringVar(&readyToken, "ready-token", "", "One-time token that tells MainPath when this project is running")
	cmd.Flags().BoolVar(&startFeedback, "feedback", false, "Start a local feedback instance with the website")
	cmd.SetHelpFunc(func(c *cobra.Command, args []string) {
		if rctx, err := repo.DetectFromCWD(); err == nil {
			configureRunLocalHelp(c, rctx)
		}
		c.Parent().HelpFunc()(c, args)
	})
	return cmd
}

func configureRunLocalHelp(cmd *cobra.Command, rctx *repo.Context) {
	whitelabel := rctx.Config.Whitelabel.Enabled && rctx.Config.Whitelabel.PerVariant
	cmd.Long = runlocal.RunLocalUsage(rctx.Config.Category, whitelabel, rctx.Config.TechStack)
	if !whitelabel {
		_ = cmd.Flags().MarkHidden("variation")
	}
}
