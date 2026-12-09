package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func newPortsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ports",
		Short: "Show configured local ports for the current repository",
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			p := rctx.Config.Ports
			if p.BackendAPI > 0 {
				fmt.Printf("backendApi: %d\n", p.BackendAPI)
			}
			if p.Web > 0 {
				fmt.Printf("web: %d\n", p.Web)
			}
			if p.Homepage > 0 {
				fmt.Printf("homepage: %d\n", p.Homepage)
			}
			if p.AppPortBase > 0 {
				stride := p.Stride
				if stride == 0 {
					stride = 20
				}
				mobileSlots := p.MobileSlots
				if mobileSlots == 0 {
					mobileSlots = 4
				}
				fmt.Println(mobile.FormatAppPortBlock(p.AppPortBase, stride, mobileSlots))
			}
			return nil
		},
	}
}
