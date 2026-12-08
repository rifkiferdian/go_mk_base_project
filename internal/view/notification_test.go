package view

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDummyNotificationsOnlyRenderedForSuperadmin(t *testing.T) {
	r, err := New("../../web/templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		roles   string
		visible bool
	}{{"superadmin", true}, {"supervisor, superadmin", true}, {"supervisor", false}, {"hrd", false}, {"manager", false}, {"superadmin_copy", false}, {"", false}} {
		w := httptest.NewRecorder()
		// Render the shared topbar directly, since login does not use it.
		if err := r.pages["auth/login.html"].ExecuteTemplate(w, "appTopbar", map[string]any{"RoleName": tc.roles}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(w.Body.String(), "data-notification-wrapper") != tc.visible || strings.Contains(w.Body.String(), "Penilaian baru diajukan") != tc.visible {
			t.Fatalf("role %q: notification visibility must be %v", tc.roles, tc.visible)
		}
	}
}
