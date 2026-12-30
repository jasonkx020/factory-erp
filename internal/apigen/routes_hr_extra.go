package apigen

import "github.com/gin-gonic/gin"

// RegisterHRExtra mounts HR delivery routes not yet in OpenAPI gen.
func RegisterHRExtra(r *gin.RouterGroup, h Handler) {
	r.POST("/hr/leave-requests/:id/approve", h.Dispatch("POST", "/api/v1/hr/leave-requests/{id}/approve", "/hr/leave-requests/:id/approve", "hr/leave-requests", "action:approve"))
	r.POST("/hr/leave-requests/:id/reject", h.Dispatch("POST", "/api/v1/hr/leave-requests/{id}/reject", "/hr/leave-requests/:id/reject", "hr/leave-requests", "action:reject"))
	r.POST("/hr/overtime-patches/:id/approve", h.Dispatch("POST", "/api/v1/hr/overtime-patches/{id}/approve", "/hr/overtime-patches/:id/approve", "hr/overtime-patches", "action:approve"))
	r.POST("/hr/overtime-patches/:id/reject", h.Dispatch("POST", "/api/v1/hr/overtime-patches/{id}/reject", "/hr/overtime-patches/:id/reject", "hr/overtime-patches", "action:reject"))
	r.POST("/hr/overtime-patches/:id/cancel", h.Dispatch("POST", "/api/v1/hr/overtime-patches/{id}/cancel", "/hr/overtime-patches/:id/cancel", "hr/overtime-patches", "action:cancel"))
	r.POST("/hr/attendance-perf-summaries/recalc", h.Dispatch("POST", "/api/v1/hr/attendance-perf-summaries/recalc", "/hr/attendance-perf-summaries/recalc", "hr/attendance-perf-summaries", "action:recalc"))
	r.POST("/hr/id-card/ocr", h.Dispatch("POST", "/api/v1/hr/id-card/ocr", "/hr/id-card/ocr", "hr/employees", "create"))
	r.GET("/hr/employee-imports", h.Dispatch("GET", "/api/v1/hr/employee-imports", "/hr/employee-imports", "hr/employee-imports", "list"))
	r.GET("/hr/employee-imports/template", h.Dispatch("GET", "/api/v1/hr/employee-imports/template", "/hr/employee-imports/template", "hr/employee-imports", "list"))
	r.POST("/hr/tool-issues/:id/approve", h.Dispatch("POST", "/api/v1/hr/tool-issues/{id}/approve", "/hr/tool-issues/:id/approve", "hr/tool-issues", "action:approve"))
	r.POST("/hr/tool-issues/:id/reject", h.Dispatch("POST", "/api/v1/hr/tool-issues/{id}/reject", "/hr/tool-issues/:id/reject", "hr/tool-issues", "action:reject"))
	r.POST("/hr/tool-issues/:id/return-request", h.Dispatch("POST", "/api/v1/hr/tool-issues/{id}/return-request", "/hr/tool-issues/:id/return-request", "hr/tool-issues", "action:return-request"))
	r.POST("/hr/tool-issues/:id/return-confirm", h.Dispatch("POST", "/api/v1/hr/tool-issues/{id}/return-confirm", "/hr/tool-issues/:id/return-confirm", "hr/tool-issues", "action:return-confirm"))
}
