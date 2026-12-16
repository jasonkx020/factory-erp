package apigen

import "github.com/gin-gonic/gin"

// RegisterInventoryExtra mounts inventory helper routes beyond OpenAPI gen.
// warehouses 已由 OpenAPI gen-routes 注册，此处勿重复挂载。
func RegisterInventoryExtra(r *gin.RouterGroup, h Handler) {
	r.POST("/inventory/material-to-payables/:id/pay",
		h.Dispatch("POST", "/api/v1/inventory/material-to-payables/{id}/pay", "/inventory/material-to-payables/:id/pay", "inventory/material-to-payables", "action:pay"))

	// 主路径：板码；旧 /inventory/box-codes* 仍由 OpenAPI gen 注册并转发同一套 handlers
	r.GET("/inventory/board-codes", h.Dispatch("GET", "/api/v1/inventory/board-codes", "/inventory/board-codes", "inventory/board-codes", "list"))
	r.POST("/inventory/board-codes", h.Dispatch("POST", "/api/v1/inventory/board-codes", "/inventory/board-codes", "inventory/board-codes", "create"))
	r.GET("/inventory/board-codes/trace/:code", h.Dispatch("GET", "/api/v1/inventory/board-codes/trace/{code}", "/inventory/board-codes/trace/:code", "inventory/board-codes/trace", "get"))
	r.GET("/inventory/board-codes/:id", h.Dispatch("GET", "/api/v1/inventory/board-codes/{id}", "/inventory/board-codes/:id", "inventory/board-codes", "get"))
	r.POST("/inventory/board-codes/:id/bind", h.Dispatch("POST", "/api/v1/inventory/board-codes/{id}/bind", "/inventory/board-codes/:id/bind", "inventory/board-codes", "action:bind"))
	r.POST("/inventory/board-codes/:id/destroy", h.Dispatch("POST", "/api/v1/inventory/board-codes/{id}/destroy", "/inventory/board-codes/:id/destroy", "inventory/board-codes", "action:destroy"))
	r.POST("/inventory/board-codes/:id/recycle", h.Dispatch("POST", "/api/v1/inventory/board-codes/{id}/recycle", "/inventory/board-codes/:id/recycle", "inventory/board-codes", "action:recycle"))
}
