package integration

// StockMove is a physical quantity change owned by ERP inventory.
type StockMove struct {
	IdempotencyKey string  `json:"idempotency_key"`
	DocNo          string  `json:"doc_no"`
	DocType        string  `json:"doc_type"`
	BizDate        string  `json:"biz_date"`
	WarehouseID    int64   `json:"warehouse_id"`
	ProductID      int64   `json:"product_id"`
	Qty            float64 `json:"qty"`
	Direction      string  `json:"direction"`
	BatchNo        string  `json:"batch_no"`
	BoardCodeID     int64   `json:"board_code_id"`
	ClearBox       bool    `json:"clear_box"`
	Remark         string  `json:"remark"`
}

// PieceworkEntry is confirmed output weight for ERP payroll.
type PieceworkEntry struct {
	IdempotencyKey string  `json:"idempotency_key"`
	WorkerID       int64   `json:"worker_id"`
	ProcessID      int64   `json:"process_id"`
	BizDate        string  `json:"biz_date"`
	Qty            float64 `json:"qty"`
	Amount         float64 `json:"amount"`
	Rate           float64 `json:"rate"`
}

// FarmerReceipt is weigh net weight used to open a farmer settlement.
type FarmerReceipt struct {
	IdempotencyKey string  `json:"idempotency_key"`
	FarmerID       int64   `json:"farmer_id"`
	WeighTicketID  int64   `json:"weigh_ticket_id"`
	BizDate        string  `json:"biz_date"`
	NetWeight      float64 `json:"net_weight"`
	UnitPrice      float64 `json:"unit_price"`
	FreightFee     float64 `json:"freight_fee"`
	LoadingFee     float64 `json:"loading_fee"`
	WeighFee       float64 `json:"weigh_fee"`
	Grade          string  `json:"grade"`
	Remark         string  `json:"remark"`
}

// ProductionOrder is an ERP task released to MES.
type ProductionOrder struct {
	IdempotencyKey string  `json:"idempotency_key"`
	DocNo          string  `json:"doc_no"`
	ProductID      int64   `json:"product_id"`
	Qty            float64 `json:"qty"`
	BizDate        string  `json:"biz_date"`
}

// StockPoster posts inventory movements to whichever process owns the ledger.
type StockPoster interface {
	PostStockMove(StockMove) (int64, error)
}

// PieceworkPoster sends confirmed labor quantities to ERP payroll.
type PieceworkPoster interface {
	PostPiecework(PieceworkEntry) error
}

// SettlementPoster opens farmer settlement from a weigh receipt.
type SettlementPoster interface {
	PostFarmerReceipt(FarmerReceipt) (int64, error)
}

// MasterData is the ERP-owned catalog MES may cache.
type MasterData interface {
	Masters(since string) (map[string]any, error)
}
