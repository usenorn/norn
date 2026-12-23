package auditexport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/service"
	auditsvc "github.com/usenorn/norn/internal/service/audit"
)

func exportAnswering(t *testing.T, entries int, failure error) (*httptest.ResponseRecorder, any) {
	t.Helper()

	log := auditsvc.NewMockAuditLog(gomock.NewController(t))
	log.EXPECT().Export(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(
			_ context.Context,
			_ service.AuditScope,
			_ service.ListAuditInput,
			emit func(entity.AuditEntry) error,
		) error {
			for range entries {
				if err := emit(entity.AuditEntry{ID: uuid.New()}); err != nil {
					return err
				}
			}

			return failure
		},
	)

	recorder := httptest.NewRecorder()

	var aborted any

	func() {
		defer func() { aborted = recover() }()

		New(log).ServeInstance(recorder, httptest.NewRequest(http.MethodGet, InstancePath, nil))
	}()

	return recorder, aborted
}

func TestAnExportCutShortNeverLooksComplete(t *testing.T) {
	_, aborted := exportAnswering(t, 3, errors.New("the database went away"))

	if err, ok := aborted.(error); !ok || !errors.Is(err, http.ErrAbortHandler) {
		t.Fatalf("aborted with %v, want http.ErrAbortHandler", aborted)
	}
}

func TestAnExportThatNeverStartedAnswersWithAProblem(t *testing.T) {
	recorder, aborted := exportAnswering(t, 0, errors.New("the database went away"))

	if aborted != nil {
		t.Fatalf("aborted with %v, want an answer", aborted)
	}

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestACompleteExportCarriesEveryRecord(t *testing.T) {
	recorder, aborted := exportAnswering(t, flushEvery+5, nil)

	if aborted != nil {
		t.Fatalf("aborted with %v, want an answer", aborted)
	}

	lines := 0

	for _, written := range recorder.Body.Bytes() {
		if written == '\n' {
			lines++
		}
	}

	if lines != flushEvery+5 {
		t.Fatalf("exported %d records, want %d", lines, flushEvery+5)
	}
}
