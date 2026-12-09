package provisioning

import (
	"strings"
	"testing"
)

func TestMapRawStatusMessagesHaveNoForbiddenTerms(t *testing.T) {
	raws := []string{"pending", "running", "success", "failed", "canceled", ""}
	phases := []Phase{PhaseCreating, PhaseUpdating, PhaseDeleting, PhaseNone}
	subjects := []Subject{SubjectProject, SubjectWorkspace, SubjectOrganization, SubjectServer, SubjectGitlabAccess}

	for _, subject := range subjects {
		for _, phase := range phases {
			for _, raw := range raws {
				st := MapRawStatus(subject, "id-1", "Demo", phase, raw, "2026-01-01T00:00:00Z")
				if ContainsForbiddenTerms(st.Message) {
					t.Fatalf("message leaked forbidden term: %q (raw=%s subject=%s)", st.Message, raw, subject)
				}
				if ContainsForbiddenTerms(string(st.State)) || ContainsForbiddenTerms(string(st.Phase)) {
					t.Fatalf("state/phase leaked forbidden term: %+v", st)
				}
			}
		}
	}
}

func TestFromAPISubject(t *testing.T) {
	if got := FromAPISubject("infrastructure"); got != SubjectServer {
		t.Fatalf("got %s", got)
	}
	if got := FromAPISubject("gitlabUser"); got != SubjectGitlabAccess {
		t.Fatalf("got %s", got)
	}
}

func TestToAPISubject(t *testing.T) {
	api, ok := ToAPISubject(SubjectServer)
	if !ok || api != APISubjectInfrastructure {
		t.Fatalf("got %s ok=%v", api, ok)
	}
}

func TestSuccessMessageCapitalization(t *testing.T) {
	st := MapRawStatus(SubjectProject, "p1", "", PhaseCreating, "success", "")
	if !strings.HasPrefix(st.Message, "Project") {
		t.Fatalf("unexpected message: %s", st.Message)
	}
}
