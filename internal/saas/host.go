package saas

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"
)

// ResolveTenantCodeFromHost extracts tenant code from Host / X-Forwarded-Host.
// Examples: plant_a.example.com → plant_a; demo.localhost → demo.
// Skips www/api/admin/platform and bare IPs / localhost without subdomain.
func ResolveTenantCodeFromHost(host, baseDomain string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if i := strings.Index(host, ":"); i >= 0 {
		host = host[:i]
	}
	if host == "" || host == "localhost" || net.ParseIP(host) != nil {
		return ""
	}
	baseDomain = strings.ToLower(strings.TrimSpace(baseDomain))
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return ""
	}
	sub := parts[0]
	switch sub {
	case "www", "api", "admin", "platform", "app", "portal", "mes":
		return ""
	}
	if baseDomain != "" {
		if !strings.HasSuffix(host, "."+baseDomain) && host != baseDomain {
			// still allow *.localhost style for local: demo.localhost
			if !strings.HasSuffix(host, ".localhost") {
				return ""
			}
		}
		if host == baseDomain {
			return ""
		}
	}
	return sub
}

// ResolveTenantCode prefers explicit code, then X-Tenant-Code, then Host.
func ResolveTenantCode(c *gin.Context, explicit, baseDomain string) string {
	code := strings.ToLower(strings.TrimSpace(explicit))
	if code != "" {
		return code
	}
	if c != nil {
		if h := strings.TrimSpace(c.GetHeader("X-Tenant-Code")); h != "" {
			return strings.ToLower(h)
		}
		host := c.GetHeader("X-Forwarded-Host")
		if host == "" {
			host = c.Request.Host
		}
		if i := strings.Index(host, ","); i >= 0 {
			host = strings.TrimSpace(host[:i])
		}
		if fromHost := ResolveTenantCodeFromHost(host, baseDomain); fromHost != "" {
			return fromHost
		}
	}
	return ""
}
