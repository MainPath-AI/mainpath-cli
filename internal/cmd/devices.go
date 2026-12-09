package cmd

import (
	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/devices"
)

func newDevicesCmd() *cobra.Command {
	var platformFilter string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "devices",
		Short: "List mobile development devices",
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "List iOS and Android devices",
		RunE: func(_ *cobra.Command, _ []string) error {
			return devices.List(platformFilter, asJSON)
		},
	}
	list.Flags().StringVar(&platformFilter, "platform", "all", "Filter: ios, android, or all")
	list.Flags().BoolVar(&asJSON, "json", false, "Output JSON")
	cmd.AddCommand(list)
	return cmd
}
