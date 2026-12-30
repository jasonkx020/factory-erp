package app

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/apigen"
	"erp/internal/auth"
	"erp/internal/biz"
	"erp/internal/config"
	"erp/internal/mes"
	"erp/internal/mes/cassava"
	"erp/internal/middleware"
	erpmqtt "erp/internal/mqtt"
	"erp/internal/notify"
	"erp/internal/ocr"
	"erp/internal/opsassist"
	"erp/internal/persistence"
	"erp/internal/saas"
	"erp/internal/security"
	"erp/internal/server/health"
	"erp/internal/webui"
)

type App struct {
	Cfg        *config.Config
	DB         *persistence.DB
	Eng        *gin.Engine
	mqttHub    *erpmqtt.Hub
	notifyStop chan struct{}
}

func New(cfgPath string) (*App, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	db, err := persistence.Open(cfg)
	if err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	// Windows 控制台常无法解析 ANSI 颜色码，表现为 [97;42m 一类乱码
	if runtime.GOOS == "windows" {
		gin.DisableConsoleColor()
	}
	eng := gin.New()
	eng.Use(gin.Recovery(), gin.Logger(), middleware.CORS(cfg.CORS.AllowOrigins))

	permit := []string{
		"/api/v1/health",
		"/api/v1/ready",
		"/api/v1/live",
		"/api/v1/metrics",
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
		"/api/v1/auth/oauth/token",
		"/api/v1/platform/auth/login",
		"/api/v1/mqtt/auth",
		"/api/v1/mqtt/superuser",
		"/api/v1/mqtt/acl",
		"/api/v1/integration/stock-moves",
		"/api/v1/integration/piecework-entries",
		"/api/v1/integration/farmer-receipts",
		"/api/v1/integration/masters",
		"/api/v1/integration/production-orders",
		"/api/v1/integration/wip",
		"/api/v1/integration/station-events",
		"/api/v1/integration/inbox-exists",
		"/files",
	}
	eng.Use(middleware.Metrics())
	role := strings.ToLower(strings.TrimSpace(cfg.Runtime.Role))
	// Default / empty / combined = single-port ERP+MES. Dual-process mes role remains optional.
	if role == "" {
		role = "combined"
	}
	var hydrate func(*security.Claims, string)
	if role == "mes" && cfg.Integration.PeerBase != "" {
		hydrate = hydrateFromPeer(cfg.Integration.PeerBase)
	}
	if hydrate != nil {
		eng.Use(middleware.JWTHydrate(cfg.JWT.Secret, db.SQL, permit, hydrate, webui.IsStaticPath))
	} else {
		eng.Use(middleware.JWT(cfg.JWT.Secret, db.SQL, permit, webui.IsStaticPath))
	}
	eng.Use(saas.TenantFromClaims(db.SQL, db.Driver, permit, webui.IsStaticPath))
	eng.Use(middleware.Audit(db.SQL))
	_ = os.MkdirAll(filepath.Join("data", "uploads"), 0o755)
	eng.Static("/files", "data")

	saas.EnsureSchema(db.SQL, db.Driver)
	saas.EnsurePlatformAdmin(db.SQL)
	saas.AttachDemoOwner(db.SQL)

	if role != "mes" {
		biz.EnsureDomainPermissions(db.SQL)
		biz.EnsurePayWorkerDailyRate(db.SQL)
		biz.EnsureShiftPlanSchema(db.SQL)
		biz.EnsureWeighConsistencySchema(db.SQL)
		biz.EnsureDemoRoleUsers(db.SQL)
		biz.EnsureRoutingStepStationColumns(db.SQL)
		if cfg.Seed.DemoEnabled() {
			biz.EnsureCleanDevWageRates(db.SQL)
			biz.EnsureDemoData(db.SQL)
			biz.EnsureSeedFlowGraphs(db.SQL)
		}
		biz.EnsureFounderSuperuser(db.SQL)
		saas.AttachDemoOwner(db.SQL)
	}

	hub := erpmqtt.NewHub(cfg)
	notifySvc := notify.New(db.SQL, cfg, hub)
	mqttAuth := erpmqtt.NewAuthHandler(cfg)
	mqttAuth.Register(eng)

	v1 := eng.Group("/api/v1")
	health.Register(v1, db.SQL, db.Driver)
	middleware.RegisterMetrics(v1)
	if role != "mes" {
		auth.Register(v1, &auth.Handler{DB: db.SQL, Cfg: cfg})
		saas.RegisterPlatform(v1, &saas.PlatformHandler{DB: db.SQL, Cfg: cfg})
		opsassist.Register(v1, &opsassist.Handler{DB: db.SQL})
	}

	engine := apigen.NewEngine(db.SQL, db.Driver)
	if cfg.Trace.HMACSecret != "" {
		engine.Biz.TraceHMACSecret = cfg.Trace.HMACSecret
	}
	engine.Biz.OCREnabled = cfg.OCR.Enabled
	engine.Biz.OCRProvider = cfg.OCR.Provider
	engine.Biz.OCR = ocr.New(ocr.Config{
		Enabled:        cfg.OCR.Enabled,
		Provider:       cfg.OCR.Provider,
		BaiduAPIKey:    cfg.OCR.Baidu.APIKey,
		BaiduSecretKey: cfg.OCR.Baidu.SecretKey,
	})
	engine.Biz.Notify = notifySvc
	engine.Biz.Role = role
	engine.Biz.IntegrationToken = cfg.Integration.ServiceToken
	if role == "mes" && cfg.Integration.PeerBase != "" {
		engine.Biz.Remote = &biz.IntegrationClient{BaseURL: cfg.Integration.PeerBase, Token: cfg.Integration.ServiceToken}
	}
	if cfg.Integration.ErpDSN != "" && cfg.Integration.ErpDSN != cfg.Database.DSN {
		clone := *cfg
		clone.Database.DSN = cfg.Integration.ErpDSN
		clone.Database.InitSchema = false
		clone.Seed.Demo = boolPtr(false)
		erpConn, err := persistence.Open(&clone)
		if err != nil {
			return nil, err
		}
		engine.Biz.ErpDB = erpConn.SQL
	}
	h := apigen.RoleHandler{Inner: engine, Role: role}
	apigen.RegisterGenerated(v1, h)
	apigen.RegisterHRExtra(v1, h)
	apigen.RegisterPayrollExtra(v1, h)
	apigen.RegisterApprovalExtra(v1, h)
	apigen.RegisterPurchaseExtra(v1, h)
	apigen.RegisterCRMExtra(v1, h)
	apigen.RegisterProductionExtra(v1, h)
	apigen.RegisterSalesExtra(v1, h)
	apigen.RegisterInventoryExtra(v1, h)
	apigen.RegisterFinanceExtra(v1, h)
	apigen.RegisterReportExtra(v1, h)
	apigen.RegisterWorkflowExtra(v1, h)
	apigen.RegisterPlantingExtra(v1, h)
	apigen.RegisterIntegration(v1, h)

	// MES module (interfaces + cassava) on same port when combined/erp/empty.
	if role == "combined" || role == "erp" || role == "mes" {
		mesMod := cassava.NewModule(engine.Biz)
		mes.Mount(v1, mesMod)
	}

	stop := make(chan struct{})
	go notifySvc.StartPublisher(stop)
	if role == "mes" || role == "combined" || role == "" {
		engine.Biz.StartOutboxWorker(stop)
	}

	uiFS, uiErr := webui.Open(cfg.Server.WebRoot)
	if uiErr != nil {
		log.Printf("webui: open failed: %v (continuing without UI)", uiErr)
	} else {
		webui.Register(eng, uiFS)
		if uiFS.Source == webui.SourceExternal {
			log.Printf("webui: serving external root %s", uiFS.Root)
		} else {
			log.Printf("webui: serving embedded dist")
		}
	}

	// 生产关闭 debug；demo/开发仅 sys_admin 可访问
	if cfg.Seed.DemoEnabled() {
		v1.GET("/_debug/routes", func(c *gin.Context) {
			claims := middleware.Claims(c)
			if claims == nil || !biz.ClaimsIsSysAdmin(claims.Roles, claims.Permissions) {
				c.AbortWithStatusJSON(403, gin.H{"code": 0, "msg": "PERM_DENIED"})
				return
			}
			routes := apigen.DumpRoutes(eng)
			_ = writeRoutesJSON(routes)
			c.JSON(200, gin.H{"code": 1, "msg": "ok", "data": gin.H{"routes": routes, "count": len(routes)}})
		})
	}

	return &App{Cfg: cfg, DB: db, Eng: eng, mqttHub: hub, notifyStop: stop}, nil
}

func boolPtr(v bool) *bool { return &v }

func hydrateFromPeer(peerBase string) func(*security.Claims, string) {
	type entry struct {
		roles []string
		perms []string
		until time.Time
	}
	var mu sync.Mutex
	cache := map[int64]entry{}
	client := &http.Client{Timeout: 5 * time.Second}
	return func(claims *security.Claims, raw string) {
		if claims == nil || claims.UserID <= 0 {
			return
		}
		mu.Lock()
		if hit, ok := cache[claims.UserID]; ok && time.Now().Before(hit.until) {
			claims.Roles = hit.roles
			claims.Permissions = hit.perms
			mu.Unlock()
			return
		}
		mu.Unlock()
		req, err := http.NewRequest(http.MethodGet, strings.TrimRight(peerBase, "/")+"/auth/me", nil)
		if err != nil {
			return
		}
		req.Header.Set("Authorization", "Bearer "+raw)
		res, err := client.Do(req)
		if err != nil {
			return
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		var env struct {
			Code int `json:"code"`
			Data struct {
				Roles       []string `json:"roles"`
				Permissions []string `json:"permissions"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &env) != nil || env.Code != 1 {
			return
		}
		claims.Roles = env.Data.Roles
		claims.Permissions = env.Data.Permissions
		mu.Lock()
		cache[claims.UserID] = entry{roles: env.Data.Roles, perms: env.Data.Permissions, until: time.Now().Add(45 * time.Second)}
		mu.Unlock()
	}
}

func writeRoutesJSON(routes []map[string]string) error {
	b, err := json.MarshalIndent(routes, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join("scripts", "gin_routes.json")
	_ = os.MkdirAll("scripts", 0o755)
	return os.WriteFile(path, b, 0o644)
}

func (a *App) Run() error {
	_ = writeRoutesJSON(apigen.DumpRoutes(a.Eng))
	log.Printf("erp-api listening on %s (driver=%s mqtt=%v)", a.Cfg.Server.Addr, a.DB.Driver, a.Cfg.Mqtt.Enabled)
	return a.Eng.Run(a.Cfg.Server.Addr)
}

func (a *App) Close() {
	if a.notifyStop != nil {
		close(a.notifyStop)
	}
	if a.mqttHub != nil {
		a.mqttHub.Close()
	}
	_ = a.DB.Close()
}
