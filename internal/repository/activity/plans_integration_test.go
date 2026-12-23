package activity

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestStateChangesAreReadWithoutTheRestOfAnIssuesHistory(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_activity_plans")
	issues := []string{uuid.NewString(), uuid.NewString()}

	const index = "workspace_activity_state_changes_idx"

	for name, plan := range map[string]string{
		"state changes":       postgrestest.OrderedPlan(t, client, stateChangesQuery, issues, time.Now()),
		"last status changes": postgrestest.OrderedPlan(t, client, lastStatusChangesQuery, issues),
	} {
		if !strings.Contains(plan, index) {
			t.Errorf(
				"%s are not read from %s, so a cycle report walks every comment and edit its "+
					"issues ever had:\n%s",
				name, index, plan,
			)
		}
	}
}
