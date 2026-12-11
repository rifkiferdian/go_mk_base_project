package employee

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
	"net/http/httptest"
	"testing"
)

func TestRelatedDeletionRequiresSuperadmin(t *testing.T) {
	repository := &Repository{}
	for _, ctx := range []context.Context{context.Background(), storescope.With(context.Background(), storescope.Scope{IDs: []uint64{1}})} {
		if err := repository.deleteEmployeeWithRelations(ctx, 1); !errors.Is(err, ErrInUse) {
			t.Fatalf("unauthorized deletion: %v", err)
		}
	}
}
func TestDeletionPreviewRejectsNonSuperadmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, scope := range []storescope.Scope{{}, {IDs: []uint64{1}}} {
		response := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(response)
		c.Request = httptest.NewRequest("GET", "/master/employees/1/delete-preview", nil)
		c.Set(storescope.Key, scope)
		handler := &Handler{}
		handler.EmployeeDeletionPreview(c)
		if response.Code != 403 {
			t.Fatalf("got status %d", response.Code)
		}
	}
}
