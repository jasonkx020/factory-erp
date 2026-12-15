package apigen

import "github.com/gin-gonic/gin"

func RegisterFinanceExtra(r *gin.RouterGroup, h Handler) {
	r.POST("/finance/vouchers/:id/post", h.Dispatch("POST", "/api/v1/finance/vouchers/{id}/post", "/finance/vouchers/:id/post", "finance/vouchers", "action:post"))

	r.GET("/finance/tax-profile", h.Dispatch("GET", "/api/v1/finance/tax-profile", "/finance/tax-profile", "finance/tax-profile", "list"))
	r.PUT("/finance/tax-profile", h.Dispatch("PUT", "/api/v1/finance/tax-profile", "/finance/tax-profile", "finance/tax-profile", "replace"))
	r.POST("/finance/tax-profile", h.Dispatch("POST", "/api/v1/finance/tax-profile", "/finance/tax-profile", "finance/tax-profile", "create"))

	r.POST("/finance/invoices/:id/certify", h.Dispatch("POST", "/api/v1/finance/invoices/{id}/certify", "/finance/invoices/:id/certify", "finance/invoices", "action:certify"))
	r.POST("/finance/invoices/:id/post-voucher", h.Dispatch("POST", "/api/v1/finance/invoices/{id}/post-voucher", "/finance/invoices/:id/post-voucher", "finance/invoices", "action:post-voucher"))

	// static paths before :id
	r.GET("/finance/vat-periods", h.Dispatch("GET", "/api/v1/finance/vat-periods", "/finance/vat-periods", "finance/vat-periods", "list"))
	r.POST("/finance/vat-periods/generate", h.Dispatch("POST", "/api/v1/finance/vat-periods/generate", "/finance/vat-periods/generate", "finance/vat-periods", "action:generate"))
	r.GET("/finance/vat-periods/export", h.Dispatch("GET", "/api/v1/finance/vat-periods/export", "/finance/vat-periods/export", "finance/vat-periods", "action:export"))
	r.GET("/finance/vat-periods/:id/export", h.Dispatch("GET", "/api/v1/finance/vat-periods/{id}/export", "/finance/vat-periods/:id/export", "finance/vat-periods", "action:export"))
	r.GET("/finance/vat-periods/:id", h.Dispatch("GET", "/api/v1/finance/vat-periods/{id}", "/finance/vat-periods/:id", "finance/vat-periods", "get"))

	r.GET("/finance/vat-reconcile", h.Dispatch("GET", "/api/v1/finance/vat-reconcile", "/finance/vat-reconcile", "finance/vat-reconcile", "list"))
	r.GET("/finance/trial-balance", h.Dispatch("GET", "/api/v1/finance/trial-balance", "/finance/trial-balance", "finance/trial-balance", "list"))
	r.GET("/finance/journal", h.Dispatch("GET", "/api/v1/finance/journal", "/finance/journal", "finance/journal", "list"))
}
