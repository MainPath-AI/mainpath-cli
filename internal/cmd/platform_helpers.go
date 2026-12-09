package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func ensureProjectMemberships(client *apapi.Client, memberships []apapi.ProjectMembershipAssignment) ([]apapi.ProjectMembershipAssignment, error) {
	if len(memberships) > 0 {
		return memberships, nil
	}
	profile, err := auth.GetMe(client.Credentials())
	if err != nil {
		return nil, err
	}
	return []apapi.ProjectMembershipAssignment{{
		UserID:      profile.ID,
		AccessLevel: "maintainer",
	}}, nil
}

func loadProjectCreateFromJSON(path string) (apapi.ProjectCreateRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return apapi.ProjectCreateRequest{}, err
	}
	var req apapi.ProjectCreateRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return apapi.ProjectCreateRequest{}, err
	}
	if req.Name == "" {
		return apapi.ProjectCreateRequest{}, fmt.Errorf("project JSON requires name")
	}
	return req, nil
}

func loadProjectUpdateFromJSON(path string) (apapi.ProjectUpdateRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return apapi.ProjectUpdateRequest{}, err
	}
	var req apapi.ProjectUpdateRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return apapi.ProjectUpdateRequest{}, err
	}
	return req, nil
}

func parseDurationFlag(raw string, fallback time.Duration) time.Duration {
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func watchEntity(client *apapi.Client, subject provisioning.Subject, entityID string, interval, timeout time.Duration, asJSON bool) error {
	status, err := provisioning.Watch(context.Background(), func(ctx context.Context) (provisioning.Status, error) {
		return provisioning.ResolveStatus(ctx, client, subject, entityID)
	}, provisioning.WatchOptions{
		Interval: interval,
		Timeout:  timeout,
		OnUpdate: func(st provisioning.Status) {
			if asJSON {
				return
			}
			fmt.Fprintf(os.Stderr, "%s\n", st.Message)
		},
	})
	if err != nil {
		if asJSON {
			_ = printJSON(status)
		}
		output.Die(1, "%v", err)
	}
	if asJSON {
		return printJSON(status)
	}
	output.OK("%s", status.Message)
	return nil
}

func printMutation(asJSON bool, key string, entity any, status provisioning.Status, human string) error {
	if asJSON {
		return printJSON(map[string]any{
			key:            entity,
			"provisioning": status,
		})
	}
	output.OK("%s", human)
	if status.State == provisioning.StatePending || status.State == provisioning.StateRunning {
		fmt.Fprintf(os.Stderr, "%s\n", status.Message)
	}
	return nil
}

func currentOrgID(client *apapi.Client) string {
	return client.Credentials().OrganizationID
}
