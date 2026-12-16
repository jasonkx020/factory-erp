package middleware

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"erp/internal/alert"
)

const CtxTraceID = "trace_id"

// AuditFallbackPath is the file used when sys_operation_log insert fails.
// Override with ERP_AUDIT_FALLBACK_PATH.
var AuditFallbackPath = func() string {
	if p := strings.TrimSpace(os.Getenv("ERP_AUDIT_FALLBACK_PATH")); p != "" {
		return p
	}
	return filepath.Join("data", "logs", "audit-fallback.log")
}()

var auditFallbackMu sync.Mutex

// bodyLogWriter captures response for audit.
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Audit writes sys_operation_log for non-GET requests.
// On DB failure, appends a truncated line to AuditFallbackPath and alerts.
func Audit(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-Id")
		if traceID == "" {
			traceID = strings.ReplaceAll(uuid.NewString(), "-", "")
		}
		c.Set(CtxTraceID, traceID)
		c.Header("X-Trace-Id", traceID)

		if c.Request.Method == "GET" || c.Request.Method == "OPTIONS" || c.Request.Method == "HEAD" {
			c.Next()
			return
		}

		var reqBody []byte
		if c.Request.Body != nil {
			reqBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		}

		blw := &bodyLogWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil)}
		c.Writer = blw
		c.Next()

		claims := Claims(c)
		var userID interface{}
		if claims != nil {
			userID = claims.UserID
		}
		action := c.Request.Method + " " + c.FullPath()
		if action == c.Request.Method+" " {
			action = c.Request.Method + " " + c.Request.URL.Path
		}
		module := moduleFromPath(c.Request.URL.Path)
		detail := map[string]interface{}{
			"path":        c.Request.URL.Path,
			"query":       c.Request.URL.RawQuery,
			"status":      c.Writer.Status(),
			"request":     jsonRaw(truncateBytes(reqBody, 4096)),
			"response":    jsonRaw(truncateBytes(blw.body.Bytes(), 4096)),
			"recorded_at": time.Now().Format("2006-01-02 15:04:05"),
		}
		b, _ := json.Marshal(detail)
		refType, refID := extractRef(c, reqBody, blw.body.Bytes())
		_, err := db.Exec(
			`INSERT INTO sys_operation_log(user_id, action, module, ref_type, ref_id, detail_json, ip, trace_id, created_at)
			 VALUES(?,?,?,?,?,?,?,?,NOW())`,
			userID, action, module, refType, refID, string(b), c.ClientIP(), traceID,
		)
		if err != nil {
			alert.Default.Warn("audit_db", err.Error())
			writeAuditFallback(traceID, userID, action, module, c.ClientIP(), string(b), err)
		}
	}
}

func writeAuditFallback(traceID string, userID interface{}, action, module, ip, detailJSON string, dbErr error) {
	auditFallbackMu.Lock()
	defer auditFallbackMu.Unlock()
	path := AuditFallbackPath
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	line := map[string]interface{}{
		"ts":       time.Now().Format(time.RFC3339),
		"trace_id": traceID,
		"user_id":  userID,
		"action":   action,
		"module":   module,
		"ip":       ip,
		"detail":   truncateString(detailJSON, 8000),
		"db_error": dbErr.Error(),
	}
	raw, _ := json.Marshal(line)
	_, _ = fmt.Fprintln(f, string(raw))
}

func truncateBytes(b []byte, max int) []byte {
	if len(b) <= max {
		return b
	}
	return b[:max]
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func TraceID(c *gin.Context) string {
	if v, ok := c.Get(CtxTraceID); ok {
		if s, _ := v.(string); s != "" {
			return s
		}
	}
	return ""
}

func moduleFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 3 {
		return parts[2] // api/v1/{domain}
	}
	return path
}

func jsonRaw(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		return string(b)
	}
	return v
}

func extractRef(c *gin.Context, req, resp []byte) (string, interface{}) {
	if id := c.Param("id"); id != "" {
		return c.FullPath(), id
	}
	var m map[string]interface{}
	if json.Unmarshal(resp, &m) == nil {
		if data, ok := m["data"].(map[string]interface{}); ok {
			if id, ok := data["id"]; ok {
				return c.Request.URL.Path, id
			}
		}
	}
	_ = req
	return "", nil
}
