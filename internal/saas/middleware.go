package saas

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
	"erp/internal/security"
)

// TenantFromClaims copies JWT tenant fields into gin context and applies Postgres RLS GUC.
func TenantFromClaims(db *sql.DB, driver string, permitAll []string, skipPath ...func(string) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		for _, p := range permitAll {
			if path == p || strings.HasPrefix(path, p+"/") {
				c.Next()
				return
			}
		}
		for _, skip := range skipPath {
			if skip != nil && skip(path) {
				c.Next()
				return
			}
		}
		// Platform APIs are cross-tenant; do not bind RLS tenant.
		if strings.HasPrefix(path, "/api/v1/platform/") {
			c.Next()
			return
		}
		claims := middleware.Claims(c)
		if claims == nil || claims.TenantID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, api.Response{Code: 0, Msg: "TENANT_REQUIRED"})
			return
		}
		SetTenantContext(c, Tenant{
			ID:     claims.TenantID,
			Code:   claims.TenantCode,
			Plan:   claims.TenantPlan,
			Status: "active",
		})
		ApplyRLS(c.Request.Context(), db, driver, claims.TenantID)
		c.Next()
	}
}

// RequirePlatform marks platform-admin routes; JWT must carry platform user type.
func RequirePlatform() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := middleware.Claims(c)
		if claims == nil || claims.UserType != security.UserTypePlatform {
			c.AbortWithStatusJSON(http.StatusForbidden, api.Response{Code: 0, Msg: "PLATFORM_ONLY"})
			return
		}
		c.Next()
	}
}
