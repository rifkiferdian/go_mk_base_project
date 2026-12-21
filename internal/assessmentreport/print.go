package assessmentreport

import (
	"github.com/gin-gonic/gin"
	"mksiaga/internal/assessmentprint"
	"mksiaga/internal/auth"
	"strconv"
)

func (h *Handler) Print(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("assessmentID"), 10, 64)
	if err != nil || id == 0 {
		c.AbortWithStatus(404)
		return
	}
	user, _ := auth.CurrentUser(c)
	ctx := reportContext(c.Request.Context(), user)
	c.Request = c.Request.WithContext(ctx)
	assessmentprint.Render(c, h.appName, h.service.repository.db, id, subordinateSQL(ctx, "a.trainee_employee_id"))
}
