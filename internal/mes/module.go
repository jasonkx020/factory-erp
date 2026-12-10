package mes

import (
	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

// Module is the MES capability surface mounted on the unified API port.
// Industry packs (e.g. cassava) implement this interface.
type Module interface {
	Name() string
	Industry() string
	Capabilities() []string
	RegisterExtra(r *gin.RouterGroup)
}

// Mount publishes MES module metadata and industry-specific extras under /api/v1/mes/*.
// Core MES routes (station pass, weigh, box-code, piecework day-settle) remain on their
// existing /api/v1/production|purchase|inventory paths and are owned by RoleHandler.
func Mount(r *gin.RouterGroup, mod Module) {
	if mod == nil {
		return
	}
	r.GET("/mes/module", func(c *gin.Context) {
		api.OK(c, gin.H{
			"name":         mod.Name(),
			"industry":     mod.Industry(),
			"capabilities": mod.Capabilities(),
			"single_port":  true,
		})
	})
	mod.RegisterExtra(r)
}
