package apigen

import "github.com/gin-gonic/gin"

// RegisterReportExtra mounts cassava payable / piecework reconcile reports.
func RegisterReportExtra(r *gin.RouterGroup, h Handler) {
	r.GET("/report/farmer-payables", h.Dispatch("GET", "/api/v1/report/farmer-payables", "/report/farmer-payables", "report/farmer-payables", "list"))
	r.GET("/report/piecework-day-settle", h.Dispatch("GET", "/api/v1/report/piecework-day-settle", "/report/piecework-day-settle", "report/piecework-day-settle", "list"))
}
