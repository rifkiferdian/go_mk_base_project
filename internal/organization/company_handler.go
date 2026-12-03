package organization

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func (h *Handler) Companies(c *gin.Context) {
	items, err := h.service.Companies(c.Request.Context())
	if err != nil {
		h.internalError(c, err)
		return
	}
	used, assignments := 0, 0
	for _, item := range items {
		assignments += item.EmployeeCount
		if item.EmployeeCount > 0 {
			used++
		}
	}
	h.render(c, http.StatusOK, "organization/companies.html", "companies", gin.H{"Title": "Master PT", "Companies": items, "CompanyCount": len(items), "UsedCount": used, "EmployeeCount": assignments})
}
func (h *Handler) CreateCompany(c *gin.Context) {
	if !h.validCSRF(c) {
		return
	}
	h.redirectResult(c, "companies", h.service.CreateCompany(c.Request.Context(), CompanyInput{Code: c.PostForm("code"), Name: c.PostForm("name")}), "company-created")
}
func (h *Handler) UpdateCompany(c *gin.Context) {
	if !h.validCSRF(c) {
		return
	}
	id, ok := routeID(c)
	if !ok {
		h.redirect(c, "companies", "error", "invalid")
		return
	}
	h.redirectResult(c, "companies", h.service.UpdateCompany(c.Request.Context(), id, CompanyInput{Code: c.PostForm("code"), Name: c.PostForm("name")}), "company-updated")
}
func (h *Handler) DeleteCompany(c *gin.Context) {
	if !h.validCSRF(c) {
		return
	}
	id, ok := routeID(c)
	if !ok {
		h.redirect(c, "companies", "error", "invalid")
		return
	}
	h.redirectResult(c, "companies", h.service.DeleteCompany(c.Request.Context(), id), "company-deleted")
}
