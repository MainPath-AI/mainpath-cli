package provisioning

import (
	"context"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

// ResolveStatus loads the current user-facing setup status for a subject/entity.
func ResolveStatus(ctx context.Context, client *apapi.Client, subject Subject, entityID string) (Status, error) {
	_ = ctx
	apiSubject, ok := ToAPISubject(subject)
	if !ok {
		return IdleStatus(subject, entityID), nil
	}

	pending, err := client.ListPendingProvisions()
	if err != nil {
		return Status{}, err
	}
	for _, item := range pending {
		if !matchesPending(item, apiSubject, entityID) {
			continue
		}
		phase := PhaseFromFlags(item.IsEdit, item.IsDeletion)
		statusRaw := "pending"
		if item.PipelineID.Int64() > 0 {
			ps, err := client.GetPipelineStatus(item.PipelineID.Int64(), item.ProjectRef)
			if err == nil && ps != nil {
				statusRaw = ps.Status
				return MapRawStatus(subject, entityID, item.EntityLabel, phase, statusRaw, firstNonEmpty(ps.UpdatedAt, item.StartedAt)), nil
			}
		}
		return MapRawStatus(subject, entityID, item.EntityLabel, phase, statusRaw, item.StartedAt), nil
	}

	if subject == SubjectProject {
		sync, err := client.GetProjectLastSync(entityID)
		if err == nil && sync != nil && sync.PipelineIDValue() > 0 {
			ps, err := client.GetPipelineStatus(sync.PipelineIDValue(), sync.ProjectRefValue())
			if err == nil && ps != nil {
				state, _ := mapRaw(ps.Status, subject, PhaseUpdating)
				if state == StateRunning || state == StatePending {
					return MapRawStatus(subject, entityID, "", PhaseUpdating, ps.Status, ps.UpdatedAt), nil
				}
				if state == StateFailed {
					return MapRawStatus(subject, entityID, "", PhaseUpdating, ps.Status, ps.UpdatedAt), nil
				}
			}
		}
	}

	return IdleStatus(subject, entityID), nil
}

func matchesPending(item apapi.PendingProvision, apiSubject APISubject, entityID string) bool {
	if APISubject(item.Subject) != apiSubject {
		return false
	}
	if item.EntityID == entityID {
		return true
	}
	if apiSubject == APISubjectInfrastructure && item.CredentialID != nil && *item.CredentialID == entityID {
		return true
	}
	if apiSubject == APISubjectWorkspace && item.WorkspaceID != nil && *item.WorkspaceID == entityID {
		return true
	}
	return strings.EqualFold(item.UIAnchorID, entityID)
}

func StatusFromSync(subject Subject, entityID, entityLabel string, phase Phase, sync *apapi.GitlabSync) Status {
	if sync == nil || sync.PipelineIDValue() <= 0 {
		return IdleStatus(subject, entityID)
	}
	return FromSync(subject, entityID, entityLabel, phase, true)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
