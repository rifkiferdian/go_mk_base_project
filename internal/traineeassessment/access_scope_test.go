package traineeassessment

import (
	"context"
	"testing"
)

func TestAssessmentWideAccessComesFromPermissionContext(t *testing.T) {
	if wideAccess(context.Background()) {
		t.Fatal("missing permission context granted wide access")
	}
	if !wideAccess(withWideAccess(context.Background(), true)) {
		t.Fatal("granted permission was ignored")
	}
	if wideAccess(withWideAccess(context.Background(), false)) {
		t.Fatal("denied permission granted wide access")
	}
}
