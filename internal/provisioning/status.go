package provisioning

import (
	"strings"
	"time"
)

// Subject is the user-facing provisioning subject.
type Subject string

const (
	SubjectProject      Subject = "project"
	SubjectWorkspace    Subject = "workspace"
	SubjectOrganization Subject = "organization"
	SubjectServer       Subject = "server"
	SubjectGitlabAccess Subject = "gitlab_access"
)

// APISubject is the backend pending-provision subject string.
type APISubject string

const (
	APISubjectProject        APISubject = "project"
	APISubjectWorkspace      APISubject = "workspace"
	APISubjectOrganization   APISubject = "organization"
	APISubjectInfrastructure APISubject = "infrastructure"
	APISubjectGitlabUser     APISubject = "gitlabUser"
)

type State string

const (
	StateIdle      State = "idle"
	StatePending   State = "pending"
	StateRunning   State = "running"
	StateSucceeded State = "succeeded"
	StateFailed    State = "failed"
)

type Phase string

const (
	PhaseNone     Phase = "none"
	PhaseCreating Phase = "creating"
	PhaseUpdating Phase = "updating"
	PhaseDeleting Phase = "deleting"
)

// Status is the user-facing provisioning status (no IaC/pipeline terms).
type Status struct {
	Subject     Subject `json:"subject"`
	EntityID    string  `json:"entityId"`
	EntityLabel string  `json:"entityLabel,omitempty"`
	State       State   `json:"state"`
	Phase       Phase   `json:"phase"`
	Message     string  `json:"message"`
	UpdatedAt   string  `json:"updatedAt,omitempty"`
}

// InternalHandle holds API-only fields for polling; never expose via CLI/MCP JSON.
type InternalHandle struct {
	PipelineID  int64
	ProjectRef  string
	IsEdit      bool
	IsDeletion  bool
	EntityLabel string
	StartedAt   string
}

func ToAPISubject(s Subject) (APISubject, bool) {
	switch s {
	case SubjectProject:
		return APISubjectProject, true
	case SubjectWorkspace:
		return APISubjectWorkspace, true
	case SubjectOrganization:
		return APISubjectOrganization, true
	case SubjectServer:
		return APISubjectInfrastructure, true
	case SubjectGitlabAccess:
		return APISubjectGitlabUser, true
	default:
		return "", false
	}
}

func FromAPISubject(raw string) Subject {
	switch strings.TrimSpace(raw) {
	case string(APISubjectWorkspace):
		return SubjectWorkspace
	case string(APISubjectOrganization):
		return SubjectOrganization
	case string(APISubjectInfrastructure):
		return SubjectServer
	case string(APISubjectGitlabUser):
		return SubjectGitlabAccess
	default:
		return SubjectProject
	}
}

func PhaseFromFlags(isEdit, isDeletion bool) Phase {
	if isDeletion {
		return PhaseDeleting
	}
	if isEdit {
		return PhaseUpdating
	}
	return PhaseCreating
}

// MapRawStatus maps a GitLab-like raw status string to a user-facing Status.
func MapRawStatus(subject Subject, entityID, entityLabel string, phase Phase, rawStatus, updatedAt string) Status {
	state, message := mapRaw(rawStatus, subject, phase)
	if updatedAt == "" {
		updatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	return Status{
		Subject:     subject,
		EntityID:    entityID,
		EntityLabel: entityLabel,
		State:       state,
		Phase:       phase,
		Message:     message,
		UpdatedAt:   updatedAt,
	}
}

func IdleStatus(subject Subject, entityID string) Status {
	return Status{
		Subject:   subject,
		EntityID:  entityID,
		State:     StateIdle,
		Phase:     PhaseNone,
		Message:   "No active setup.",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func FromSync(subject Subject, entityID, entityLabel string, phase Phase, hasPipeline bool) Status {
	if !hasPipeline {
		return IdleStatus(subject, entityID)
	}
	return MapRawStatus(subject, entityID, entityLabel, phase, "pending", "")
}

func IsTerminal(state State) bool {
	return state == StateSucceeded || state == StateFailed || state == StateIdle
}

func mapRaw(raw string, subject Subject, phase Phase) (State, string) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "success":
		return StateSucceeded, successMessage(subject, phase)
	case "failed", "canceled", "cancelled":
		return StateFailed, "Setup failed."
	case "running":
		return StateRunning, runningMessage(subject, phase)
	case "created", "pending", "waiting", "waiting_for_resource", "preparing", "scheduled", "manual":
		return StatePending, "We are preparing the update."
	case "", "unknown":
		return StateIdle, "No active setup."
	default:
		return StateRunning, runningMessage(subject, phase)
	}
}

func runningMessage(subject Subject, phase Phase) string {
	label := subjectLabel(subject)
	switch phase {
	case PhaseCreating:
		return "Creating " + label + "…"
	case PhaseDeleting:
		return "Deleting " + label + "…"
	default:
		return "Your " + label + " is being updated."
	}
}

func successMessage(subject Subject, phase Phase) string {
	label := subjectLabel(subject)
	switch phase {
	case PhaseCreating:
		return strings.ToUpper(label[:1]) + label[1:] + " created."
	case PhaseDeleting:
		return strings.ToUpper(label[:1]) + label[1:] + " deleted."
	default:
		return "Setup finished."
	}
}

func subjectLabel(subject Subject) string {
	switch subject {
	case SubjectWorkspace:
		return "workspace"
	case SubjectOrganization:
		return "organization"
	case SubjectServer:
		return "server"
	case SubjectGitlabAccess:
		return "access"
	default:
		return "project"
	}
}

// ContainsForbiddenTerms reports whether s leaks internal setup terms.
func ContainsForbiddenTerms(s string) bool {
	lower := strings.ToLower(s)
	for _, term := range []string{"iac", "pipeline", "terraform", "gitlab", ".tf"} {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}
