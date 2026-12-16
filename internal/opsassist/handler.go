package opsassist

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
	"erp/internal/saas"
)

// Handler serves tenant-scoped read-only ops health + rule alerts (+ optional summary).
type Handler struct {
	DB *sql.DB
}

func Register(r *gin.RouterGroup, h *Handler) {
	r.GET("/ops/health", h.Health)
	r.GET("/ops/alerts", h.Alerts)
	r.GET("/ops/daily-brief", h.DailyBrief)
}

func (h *Handler) Health(c *gin.Context) {
	tid := saas.TenantID(c)
	if tid <= 0 {
		if cl := middleware.Claims(c); cl != nil {
			tid = cl.TenantID
		}
	}
	today := time.Now().Format("2006-01-02")
	out := gin.H{
		"tenant_id": tid,
		"as_of":     today,
		"metrics":   gin.H{},
	}
	metrics := gin.H{}
	metrics["pending_inbound"] = countQ(h.DB, `
		SELECT COUNT(1) FROM pd_process_stock_in
		WHERE status = 'pending_warehouse' AND COALESCE(tenant_id,1) = ?`, tid)
	metrics["open_weigh_tickets"] = countQ(h.DB, `
		SELECT COUNT(1) FROM pur_weigh_ticket
		WHERE is_deleted = 0 AND status NOT IN ('closed','settled','cancelled')
		  AND COALESCE(tenant_id,1) = ?`, tid)
	metrics["piecework_day_today"] = countQ(h.DB, `
		SELECT COUNT(1) FROM pd_piecework_summary WHERE biz_date = ?`, today)
	metrics["unsynced_piecework"] = countQ(h.DB, `
		SELECT COUNT(1) FROM int_piecework_entry
		WHERE COALESCE(sync_status,'pending') IN ('pending','failed')
		  AND COALESCE(tenant_id,1) = ?`, tid)
	// outbox：积压 / 死信（表可能在 mes schema；查不到则计 0）
	metrics["outbox_pending_old"] = countQ(h.DB, `
		SELECT COUNT(1) FROM int_outbox
		WHERE status='pending' AND created_at <= NOW() - INTERVAL '10 minutes'`)
	metrics["outbox_dead"] = countQ(h.DB, `
		SELECT COUNT(1) FROM int_outbox WHERE status='dead'`)
	out["metrics"] = metrics
	api.OK(c, out)
}

func (h *Handler) Alerts(c *gin.Context) {
	tid := saas.TenantID(c)
	if tid <= 0 {
		if cl := middleware.Claims(c); cl != nil {
			tid = cl.TenantID
		}
	}
	today := time.Now().Format("2006-01-02")
	alerts := []gin.H{}

	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM pd_process_stock_in
		WHERE status = 'pending_warehouse' AND COALESCE(tenant_id,1) = ?`, tid); n >= 20 {
		alerts = append(alerts, gin.H{
			"code": "PENDING_INBOUND_BACKLOG", "level": "warn",
			"title": "待入库积压", "detail": n, "hint": "请安排仓管确认入库",
		})
	} else if n >= 5 {
		alerts = append(alerts, gin.H{
			"code": "PENDING_INBOUND_BACKLOG", "level": "info",
			"title": "待入库偏多", "detail": n,
		})
	}

	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM int_piecework_entry
		WHERE COALESCE(sync_status,'pending') IN ('pending','failed')
		  AND COALESCE(tenant_id,1) = ?`, tid); n > 0 {
		alerts = append(alerts, gin.H{
			"code": "PIECEWORK_UNSYNCED", "level": "warn",
			"title": "计件日结未同步到发薪", "detail": n, "hint": "检查集成同步 / outbox",
		})
	}

	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM pd_piecework_summary WHERE biz_date = ?`, today); n == 0 {
		hour := time.Now().Hour()
		if hour >= 18 {
			alerts = append(alerts, gin.H{
				"code": "PIECEWORK_DAY_MISSING", "level": "warn",
				"title": "今日尚未计件日结", "detail": today,
			})
		}
	}

	// Loss anomaly: yield loss_rate > 0.25 today-ish
	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM pd_board_process_yield
		WHERE loss_rate > 0.25 AND created_at::text >= ?`, today); n > 0 {
		alerts = append(alerts, gin.H{
			"code": "LOSS_ANOMALY", "level": "warn",
			"title": "损耗异常偏高", "detail": n, "hint": "建议人工复核过站重量（只读提醒）",
		})
	}

	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM int_outbox WHERE status='dead'`); n > 0 {
		alerts = append(alerts, gin.H{
			"code": "OUTBOX_DEAD", "level": "critical",
			"title": "集成投递死信", "detail": n,
			"hint": "系统管理→集成同步：replay；或 POST /integration/outbox/{id}/replay；勿手改 inv_balance",
		})
	}
	if n := countQ(h.DB, `
		SELECT COUNT(1) FROM int_outbox
		WHERE status='pending' AND created_at <= NOW() - INTERVAL '10 minutes'`); n > 0 {
		alerts = append(alerts, gin.H{
			"code": "OUTBOX_PENDING_BACKLOG", "level": "warn",
			"title": "集成投递积压", "detail": n,
			"hint": "检查 mes/combined outbox worker；值班看 wf_task(integration.dead) 与集成同步页",
		})
	}

	api.OK(c, gin.H{
		"tenant_id": tid,
		"as_of":     today,
		"alerts":    alerts,
		"note":      "规则告警仅为建议，不改账、不自动过账",
	})
}

// DailyBrief returns a read-only text summary. Optional LLM can be plugged later;
// default is rule-based prose. Never writes finance/payroll.
func (h *Handler) DailyBrief(c *gin.Context) {
	tid := saas.TenantID(c)
	if tid <= 0 {
		if cl := middleware.Claims(c); cl != nil {
			tid = cl.TenantID
		}
	}
	today := time.Now().Format("2006-01-02")
	pending := countQ(h.DB, `
		SELECT COUNT(1) FROM pd_process_stock_in
		WHERE status = 'pending_warehouse' AND COALESCE(tenant_id,1) = ?`, tid)
	openWeigh := countQ(h.DB, `
		SELECT COUNT(1) FROM pur_weigh_ticket
		WHERE is_deleted = 0 AND status NOT IN ('closed','settled','cancelled')
		  AND COALESCE(tenant_id,1) = ?`, tid)
	daySettle := countQ(h.DB, `
		SELECT COUNT(1) FROM pd_piecework_summary WHERE biz_date = ?`, today)
	unsync := countQ(h.DB, `
		SELECT COUNT(1) FROM int_piecework_entry
		WHERE COALESCE(sync_status,'pending') IN ('pending','failed')
		  AND COALESCE(tenant_id,1) = ?`, tid)
	outboxDead := countQ(h.DB, `SELECT COUNT(1) FROM int_outbox WHERE status='dead'`)
	outboxOld := countQ(h.DB, `
		SELECT COUNT(1) FROM int_outbox
		WHERE status='pending' AND created_at <= NOW() - INTERVAL '10 minutes'`)

	summary := "【建议非凭证】" + today + " 运营摘要：待入库 " + strconv.FormatInt(pending, 10) +
		" 单，未闭环过磅 " + strconv.FormatInt(openWeigh, 10) + " 单，今日计件日结 " + strconv.FormatInt(daySettle, 10) +
		" 条，待同步发薪 " + strconv.FormatInt(unsync, 10) +
		" 条，outbox 死信 " + strconv.FormatInt(outboxDead, 10) +
		" / 积压 " + strconv.FormatInt(outboxOld, 10) + "。请人工确认后再操作账务。"

	api.OK(c, gin.H{
		"tenant_id":   tid,
		"as_of":       today,
		"summary":     summary,
		"disclaimer":  "建议非凭证：本摘要只读，不写账、不发薪、不自动过账",
		"llm_enabled": false,
	})
}

func countQ(db *sql.DB, q string, args ...any) int64 {
	if db == nil {
		return 0
	}
	var n sql.NullInt64
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0
	}
	return n.Int64
}
