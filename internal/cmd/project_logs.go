package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

func newProjectLogsCmd() *cobra.Command {
	var search apapi.ProjectLogSearch
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "logs <project>",
		Short: "Read a project's application logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				return err
			}
			if search.Start == "" && search.End == "" {
				search.Start = time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
			}
			result, err := client.SearchProjectLogs(cmd.Context(), project.ID, search)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(result)
			}
			return printProjectLogLines(cmd.OutOrStdout(), result)
		},
	}
	cmd.Flags().StringVarP(&search.Environment, "environment", "e", "dev", "Environment: dev, prod, or preview")
	cmd.Flags().StringVarP(&search.Query, "query", "q", `{service_name=~".+"}`, "LogQL stream query")
	cmd.Flags().IntVarP(&search.Limit, "limit", "n", 100, "Maximum number of entries (1–500)")
	cmd.Flags().StringVar(&search.Start, "start", "", "Beginning of the range in RFC3339 (default: one hour ago)")
	cmd.Flags().StringVar(&search.End, "end", "", "End of the range in RFC3339 (default: now)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the structured Loki response")
	cmd.AddCommand(newProjectLogEnvironmentsCmd())
	return cmd
}

func newProjectLogEnvironmentsCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "environments <project>",
		Short: "List the project's readable log environments",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				return err
			}
			access, err := client.ProjectLogAccess(project.ID)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(access)
			}
			for _, env := range access.ReadableEnvironments {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), env); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func printProjectLogLines(out io.Writer, raw json.RawMessage) error {
	var response struct {
		Status string
		Data   struct {
			ResultType string
			Result     []struct {
				Stream map[string]string
				Values [][]string
			}
		}
	}
	if err := json.Unmarshal(raw, &response); err != nil ||
		response.Status != "success" || response.Data.ResultType != "streams" {
		return fmt.Errorf("expected a successful LogQL stream query; use --json for metric results")
	}
	type entry struct {
		nanos   int64
		service string
		message string
	}
	var entries []entry
	for _, stream := range response.Data.Result {
		for _, value := range stream.Values {
			if len(value) < 2 {
				return fmt.Errorf("invalid log entry")
			}
			nanos, err := strconv.ParseInt(value[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid log entry timestamp")
			}
			entries = append(entries, entry{nanos, stream.Stream["service_name"], value[1]})
		}
	}
	sort.SliceStable(entries, func(a, b int) bool { return entries[a].nanos < entries[b].nanos })
	for _, item := range entries {
		when := time.Unix(0, item.nanos).UTC().Format(time.RFC3339Nano)
		if _, err := fmt.Fprintf(out, "%s  %-18s  %s\n", when, terminalLogText(item.service), terminalLogText(item.message)); err != nil {
			return err
		}
	}
	return nil
}

func terminalLogText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
}
