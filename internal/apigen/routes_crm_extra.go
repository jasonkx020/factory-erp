package apigen

import "github.com/gin-gonic/gin"

// RegisterCRMExtra mounts customer commercial APIs beyond OpenAPI gen.
func RegisterCRMExtra(r *gin.RouterGroup, h Handler) {
	r.POST("/crm/customers/:id/freeze", h.Dispatch(
		"POST", "/api/v1/crm/customers/{id}/freeze", "/crm/customers/:id/freeze", "crm/customers", "action:freeze"))
	r.POST("/crm/customers/:id/unfreeze", h.Dispatch(
		"POST", "/api/v1/crm/customers/{id}/unfreeze", "/crm/customers/:id/unfreeze", "crm/customers", "action:unfreeze"))
	r.POST("/crm/customers/:id/blacklist", h.Dispatch(
		"POST", "/api/v1/crm/customers/{id}/blacklist", "/crm/customers/:id/blacklist", "crm/customers", "action:blacklist"))
	r.POST("/crm/customers/:id/activate", h.Dispatch(
		"POST", "/api/v1/crm/customers/{id}/activate", "/crm/customers/:id/activate", "crm/customers", "action:activate"))

	r.GET("/crm/customers/:id/ship-addresses", h.Dispatch(
		"GET", "/api/v1/crm/customers/{id}/ship-addresses", "/crm/customers/:id/ship-addresses", "crm/customers", "list"))
	r.POST("/crm/customers/:id/ship-addresses", h.Dispatch(
		"POST", "/api/v1/crm/customers/{id}/ship-addresses", "/crm/customers/:id/ship-addresses", "crm/customers", "update"))
	r.DELETE("/crm/customers/:id/ship-addresses/:addrId", h.Dispatch(
		"DELETE", "/api/v1/crm/customers/{id}/ship-addresses/{addrId}", "/crm/customers/:id/ship-addresses/:addrId", "crm/customers", "update"))

	r.GET("/crm/customers/:id/change-logs", h.Dispatch(
		"GET", "/api/v1/crm/customers/{id}/change-logs", "/crm/customers/:id/change-logs", "crm/customers", "list"))
	r.GET("/crm/customers/:id/credit", h.Dispatch(
		"GET", "/api/v1/crm/customers/{id}/credit", "/crm/customers/:id/credit", "crm/customers", "list"))
}
