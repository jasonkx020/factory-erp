package cassava

import (
	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/biz"
	"erp/internal/mes"
)

// Module is the cassava (木薯粗加工) MES industry pack.
type Module struct {
	Biz *biz.Services
}

func NewModule(bizSvc *biz.Services) *Module {
	return &Module{Biz: bizSvc}
}

func (m *Module) Name() string     { return "cassava-mes" }
func (m *Module) Industry() string { return "cassava" }

func (m *Module) Capabilities() []string {
	return []string{
		"weigh",          // 过磅收货
		"station_pass",   // 工序过站
		"board_code",       // 箱码/板码
		"piecework_day",  // 计件日结（事实归 MES）
		"pending_inbound", // 待入库
		"qc_basic",       // 必要质检
	}
}

func (m *Module) RegisterExtra(r *gin.RouterGroup) {
	r.GET("/mes/cassava/profile", func(c *gin.Context) {
		api.OK(c, gin.H{
			"industry":     "cassava",
			"label":        "木薯粗加工",
			"capabilities": m.Capabilities(),
			"routes": gin.H{
				"weigh":         "/api/v1/purchase/weigh-tickets",
				"station_pass":  "/api/v1/production/station-flows",
				"board_code":      "/api/v1/inventory/box-codes",
				"piecework_day": "/api/v1/production/piecework-days",
			},
			"payroll_note": "计件事实在 MES；发薪与工资单在 ERP（同端口同租户）",
		})
	})
}

var _ mes.Module = (*Module)(nil)
