package apigen

import "github.com/gin-gonic/gin"

// RegisterIntegration mounts the ERP-MES contract. RoleHandler hides the peer's routes.
func RegisterIntegration(r *gin.RouterGroup, h Handler) {
	r.POST("/integration/stock-moves", h.Dispatch("POST", "/api/v1/integration/stock-moves", "/integration/stock-moves", "integration/stock-moves", "create"))
	r.POST("/integration/piecework-entries", h.Dispatch("POST", "/api/v1/integration/piecework-entries", "/integration/piecework-entries", "integration/piecework", "create"))
	r.POST("/integration/farmer-receipts", h.Dispatch("POST", "/api/v1/integration/farmer-receipts", "/integration/farmer-receipts", "integration/farmer-receipts", "create"))
	r.POST("/integration/inbox-exists", h.Dispatch("POST", "/api/v1/integration/inbox-exists", "/integration/inbox-exists", "integration/inbox-exists", "create"))
	r.GET("/integration/outbox", h.Dispatch("GET", "/api/v1/integration/outbox", "/integration/outbox", "integration/outbox", "list"))
	r.POST("/integration/outbox/:id/replay", h.Dispatch("POST", "/api/v1/integration/outbox/{id}/replay", "/integration/outbox/:id/replay", "integration/outbox", "replay"))
	r.POST("/integration/reconcile", h.Dispatch("POST", "/api/v1/integration/reconcile", "/integration/reconcile", "integration/reconcile", "create"))
	r.GET("/integration/masters", h.Dispatch("GET", "/api/v1/integration/masters", "/integration/masters", "integration/masters", "list"))
	r.POST("/integration/production-orders", h.Dispatch("POST", "/api/v1/integration/production-orders", "/integration/production-orders", "integration/production-orders", "create"))
	r.GET("/integration/wip", h.Dispatch("GET", "/api/v1/integration/wip", "/integration/wip", "integration/wip", "list"))
	r.GET("/integration/station-events", h.Dispatch("GET", "/api/v1/integration/station-events", "/integration/station-events", "integration/station-events", "list"))
}
