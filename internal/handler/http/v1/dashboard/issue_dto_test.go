package dashboard

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
)

func TestTheFullIssueCarriesEverythingItsSummaryDoes(t *testing.T) {
	at := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	issue := entity.Issue{
		ID:                      uuid.New(),
		WorkspaceID:             uuid.New(),
		TeamID:                  uuid.New(),
		ParentIssueID:           uuid.New(),
		ParentReference:         "PLT-4",
		ProjectID:               uuid.New(),
		ProjectName:             "Ledger",
		ProjectSlug:             "ledger",
		CycleID:                 uuid.New(),
		CycleNumber:             3,
		AssigneeAccountID:       uuid.New(),
		CreatedByAccountID:      uuid.New(),
		Estimate:                5,
		DueOn:                   "2026-12-24",
		ArchivedAt:              &at,
		SCMAutomationSuppressed: true,
		TriageState:             entity.TriageStateAccepted,
		TriageDecidedBy:         uuid.New(),
		TriageDecidedAt:         &at,
	}

	summary := reflect.ValueOf(issueSummaryDTO(issue))
	full := reflect.ValueOf(issueDTO(issue))

	for at := range summary.NumField() {
		name := summary.Type().Field(at).Name

		carried := full.FieldByName(name)
		if !carried.IsValid() || !reflect.DeepEqual(carried.Interface(), summary.Field(at).Interface()) {
			t.Errorf("%s is in the summary of an issue but not in the issue itself", name)
		}
	}
}

func TestATriageQueueCarriesTheTextAndLeavesTheDocumentOut(t *testing.T) {
	queue := triageQueueDTO(service.TriageQueue{Issues: []entity.Issue{{
		Description: "The header is lost.", DescriptionDoc: entity.NewDocument(),
	}}})

	if queue.Issues[0].Description != "The header is lost." || queue.Issues[0].DescriptionDoc != nil {
		t.Fatalf("queued issue = %+v, want its text and no document rather than an empty one", queue.Issues[0])
	}
}
