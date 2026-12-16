package apigen

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// Owns reports whether a process role should serve the OpenAPI path.
// role is combined, erp, or mes. Empty role means combined.
func Owns(role, openapiPath string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" || role == "combined" {
		return true
	}
	return ownerOf(openapiPath) == role
}

func ownerOf(openapiPath string) string {
	p := openapiPath
	switch {
	case p == "/api/v1/integration/production-orders" || p == "/api/v1/integration/wip" || p == "/api/v1/integration/station-events":
		return "mes"
	case p == "/api/v1/integration/outbox" || strings.HasPrefix(p, "/api/v1/integration/outbox/") || p == "/api/v1/integration/reconcile":
		return "mes"
	case strings.HasPrefix(p, "/api/v1/integration/"):
		return "erp"
	case isERPProduction(p):
		return "erp"
	case strings.HasPrefix(p, "/api/v1/production/"):
		return "mes"
	case hasPrefix(p,
		"/api/v1/purchase/weigh-tickets",
		"/api/v1/purchase/weigh-varieties",
		"/api/v1/purchase/weigh-flow",
		"/api/v1/purchase/trace-batch-codes",
		"/api/v1/purchase/trace-lots",
		"/api/v1/inventory/board-codes",
		"/api/v1/inventory/box-codes",
		"/api/v1/inventory/weighbridges",
		"/api/v1/inventory/workshop-stocktakes",
	):
		return "mes"
	default:
		return "erp"
	}
}

func isERPProduction(p string) bool {
	return hasPrefix(p,
		"/api/v1/production/tasks",
		"/api/v1/production/boms",
		"/api/v1/production/mrp",
		"/api/v1/production/consignments",
		"/api/v1/production/outsources",
		"/api/v1/production/cost-hide",
		"/api/v1/production/drawing",
		"/api/v1/production/task-merges",
		"/api/v1/production/work-orders",
		"/api/v1/production/requisitions",
	)
}

func hasPrefix(p string, prefixes ...string) bool {
	for _, pre := range prefixes {
		if p == pre || strings.HasPrefix(p, pre+"/") {
			return true
		}
	}
	return false
}

// RoleHandler drops routes that belong to the other process.
type RoleHandler struct {
	Inner Handler
	Role  string
}

func (h RoleHandler) Dispatch(method, openapiPath, ginPath, resourceKey, action string) gin.HandlerFunc {
	if !Owns(h.Role, openapiPath) {
		return func(c *gin.Context) {
			c.AbortWithStatusJSON(404, map[string]any{"code": 0, "msg": "WRONG_SERVICE"})
		}
	}
	return h.Inner.Dispatch(method, openapiPath, ginPath, resourceKey, action)
}
