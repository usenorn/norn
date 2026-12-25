package dashboard

import (
	"net/http"
	"testing"

	"github.com/usenorn/norn/internal/entity"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

func TestTemplateConflictsAreReportedAsConflicts(t *testing.T) {
	cases := map[string]struct {
		err  error
		code api.IssueTemplateConflictProblemCode
	}{
		"a name already in use": {entity.ErrIssueTemplateNameUsed, api.TemplateNameTaken},
		"a full shelf":          {entity.ErrTooManyIssueTemplates, api.TemplateLimitReached},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			problem, ok := problemFor(tc.err)
			if !ok {
				t.Fatalf("problemFor(%v) was not recognised", tc.err)
			}

			if problem.status != http.StatusConflict {
				t.Errorf("status = %d, want %d", problem.status, http.StatusConflict)
			}

			body, ok := problem.body.(api.IssueTemplateConflictProblem)
			if !ok {
				t.Fatalf("body = %T, want IssueTemplateConflictProblem", problem.body)
			}

			if body.Code != tc.code {
				t.Errorf("code = %q, want %q", body.Code, tc.code)
			}
		})
	}
}
