package biz

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

type postCashReq struct {
	AccountID    int64
	Direction    string
	Amount       float64
	Counterparty string
	SourceType   string
	SourceID     int64
	Remark       string
	BizDate      string
	Category     string
	SkipVoucher  bool // 调拨等由调用方单独生成一张凭证
}

func (s *Services) ensureFinanceCashColumns() {
	for _, stmt := range []string{
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS fund_account_id INTEGER`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS goods_amount DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS freight_fee DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS loading_fee DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS weigh_fee DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS pay_channel TEXT`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS pay_source TEXT`,
		`ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS settle_mode TEXT NOT NULL DEFAULT 'after_inbound'`,
		`ALTER TABLE fin_prepay_prepaid ADD COLUMN IF NOT EXISTS fund_account_id INTEGER`,
		`ALTER TABLE fin_sales_return_finance ADD COLUMN IF NOT EXISTS fund_account_id INTEGER`,
		`ALTER TABLE sl_sales_order ADD COLUMN IF NOT EXISTS received_amount DOUBLE PRECISION NOT NULL DEFAULT 0`,
	} {
		_, _ = s.DB.Exec(stmt)
	}
}

func (s *Services) defaultFundAccountID() int64 {
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM fin_fund_account WHERE COALESCE(status,'active')='active'
		ORDER BY CASE code WHEN 'CASH' THEN 0 WHEN 'BANK' THEN 1 ELSE 2 END, id LIMIT 1`).Scan(&id)
	return id
}

func (s *Services) resolveFundAccountID(raw int64) (int64, error) {
	id := raw
	if id <= 0 {
		id = s.defaultFundAccountID()
	}
	if id <= 0 {
		return 0, api.Fail("FUND_ACCOUNT_REQUIRED")
	}
	var st string
	err := s.DB.QueryRow(`SELECT COALESCE(status,'active') FROM fin_fund_account WHERE id=?`, id).Scan(&st)
	if err == sql.ErrNoRows {
		return 0, api.Fail("FUND_ACCOUNT_NOT_FOUND")
	}
	if err != nil {
		return 0, err
	}
	if st != "" && st != "active" {
		return 0, api.Fail("FUND_ACCOUNT_INACTIVE")
	}
	return id, nil
}

func (s *Services) requireOpenFinPeriod(bizDate string) error {
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	if s.finPeriodClosed(bizDate) {
		return api.Fail("PERIOD_CLOSED")
	}
	return nil
}

func (s *Services) existingLedgerID(sourceType string, sourceID int64) int64 {
	if sourceType == "" || sourceID <= 0 {
		return 0
	}
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM fin_ledger_entry WHERE source_doc_type=? AND source_doc_id=? ORDER BY id LIMIT 1`,
		sourceType, sourceID).Scan(&id)
	return id
}

func (s *Services) postCash(req postCashReq) (int64, error) {
	dir := strings.ToLower(strings.TrimSpace(req.Direction))
	if dir != "in" && dir != "out" {
		return 0, api.Fail("INVALID_DIRECTION")
	}
	if req.Amount <= 0.0001 {
		return 0, api.Fail("AMOUNT_REQUIRED")
	}
	accountID, err := s.resolveFundAccountID(req.AccountID)
	if err != nil {
		return 0, err
	}
	bizDate := strings.TrimSpace(req.BizDate)
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	if err := s.requireOpenFinPeriod(bizDate); err != nil {
		return 0, err
	}
	if exist := s.existingLedgerID(req.SourceType, req.SourceID); exist > 0 {
		return exist, nil
	}
	delta := req.Amount
	if dir == "out" {
		delta = -req.Amount
	}
	if err := s.adjustFundBalance(accountID, delta); err != nil {
		return 0, err
	}
	id, err := s.insertLedgerDated(accountID, 0, dir, req.Amount, req.Counterparty, req.SourceType, req.SourceID, req.Remark, bizDate)
	if err != nil {
		_ = s.adjustFundBalance(accountID, -delta)
		return 0, err
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		if dir == "in" {
			cat = "经营收入"
		} else {
			cat = "经营支出"
		}
	}
	_, _ = s.DB.Exec(`INSERT INTO fin_income_expense_detail(entry_id, category, amount, remark) VALUES(?,?,?,?)`,
		id, cat, req.Amount, req.Remark)
	if !req.SkipVoucher {
		_ = s.postSimpleVoucherFromCash(req, accountID)
	}
	return id, nil
}

func (s *Services) ensureFinVoucherSourceColumns() {
	_, _ = s.DB.Exec(`ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS source_doc_type TEXT`)
	_, _ = s.DB.Exec(`ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS source_doc_id INTEGER`)
	_, _ = s.DB.Exec(`ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS auto_generated INTEGER NOT NULL DEFAULT 0`)
}

func (s *Services) subjectIDByCode(code string) int64 {
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM fin_account_subject WHERE code=? ORDER BY id LIMIT 1`, code).Scan(&id)
	return id
}

func (s *Services) cashSubjectIDForFund(accountID int64) int64 {
	var code string
	_ = s.DB.QueryRow(`SELECT COALESCE(code,'') FROM fin_fund_account WHERE id=?`, accountID).Scan(&code)
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "BANK" || strings.Contains(code, "BANK") {
		if id := s.subjectIDByCode("1002"); id > 0 {
			return id
		}
	}
	if id := s.subjectIDByCode("1001"); id > 0 {
		return id
	}
	return s.subjectIDByCode("1002")
}

func (s *Services) existingAutoVoucherID(sourceType string, sourceID int64) int64 {
	if sourceType == "" || sourceID <= 0 {
		return 0
	}
	s.ensureFinVoucherSourceColumns()
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM fin_voucher WHERE source_doc_type=? AND source_doc_id=? AND COALESCE(auto_generated,0)=1 ORDER BY id LIMIT 1`,
		sourceType, sourceID).Scan(&id)
	return id
}

// insertPostedSimpleVoucher 写入已过账简易凭证（借贷各一行），幂等由调用方保证。
func (s *Services) insertPostedSimpleVoucher(bizDate, summary, sourceType string, sourceID, debitSID, creditSID int64, amount float64, lineRemark string) (int64, error) {
	if amount <= 0.0001 || debitSID <= 0 || creditSID <= 0 || debitSID == creditSID {
		return 0, api.Fail("VOUCHER_INVALID")
	}
	s.ensureFinVoucherSourceColumns()
	if sourceType != "" && sourceID > 0 {
		if exist := s.existingAutoVoucherID(sourceType, sourceID); exist > 0 {
			return exist, nil
		}
	}
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	period := bizDate
	if len(period) >= 7 {
		period = period[:7]
	}
	docNo := finDocNo("AV")
	res, err := s.DB.Exec(`INSERT INTO fin_voucher(doc_no, period, biz_date, status, summary, source_doc_type, source_doc_id, auto_generated)
		VALUES(?,?,?,'posted',?,?,?,1)`, docNo, period, bizDate, summary, nullStr(sourceType), nullInt(sourceID))
	if err != nil {
		return 0, err
	}
	vid, _ := res.LastInsertId()
	_, _ = s.DB.Exec(`INSERT INTO fin_voucher_line(voucher_id, subject_id, debit, credit, remark) VALUES(?,?,?,?,?)`,
		vid, debitSID, amount, 0, lineRemark)
	_, _ = s.DB.Exec(`INSERT INTO fin_voucher_line(voucher_id, subject_id, debit, credit, remark) VALUES(?,?,?,?,?)`,
		vid, creditSID, 0, amount, lineRemark)
	return vid, nil
}

func (s *Services) postSimpleVoucherFromCash(req postCashReq, accountID int64) error {
	src := strings.TrimSpace(req.SourceType)
	// 调拨入账侧跳过，由出账侧或专用函数生成一张凭证
	if src == "fund_transfer_in" {
		return nil
	}
	cashSID := s.cashSubjectIDForFund(accountID)
	if cashSID <= 0 {
		return nil
	}
	var debitSID, creditSID int64
	summary := strings.TrimSpace(req.Remark)
	if summary == "" {
		summary = req.Category
	}
	switch {
	case src == "receipt_writeoff" || src == "payment_recognition" || (src == "" && req.Direction == "in" && req.Category == "经营收入"):
		ar := s.subjectIDByCode("1122")
		inc := s.subjectIDByCode("5001")
		creditSID = ar
		if creditSID <= 0 {
			creditSID = inc
		}
		debitSID = cashSID
		if summary == "" {
			summary = "收款入账"
		}
	case src == "farmer_settlement":
		cost := s.subjectIDByCode("5401")
		ap := s.subjectIDByCode("2202")
		debitSID = cost
		if debitSID <= 0 {
			debitSID = ap
		}
		creditSID = cashSID
		if summary == "" {
			summary = "农户货款"
		}
	case src == "prepay_in" || (src == "prepay_prepaid" && req.Direction == "in"):
		ap := s.subjectIDByCode("2202")
		debitSID = cashSID
		creditSID = ap
		if summary == "" {
			summary = "预收"
		}
	case src == "prepay_out" || (src == "prepay_prepaid" && req.Direction == "out"):
		ap := s.subjectIDByCode("1122")
		if ap <= 0 {
			ap = s.subjectIDByCode("2202")
		}
		debitSID = ap
		creditSID = cashSID
		if summary == "" {
			summary = "预付"
		}
	case src == "sales_return_finance":
		inc := s.subjectIDByCode("5001")
		debitSID = inc
		creditSID = cashSID
		if summary == "" {
			summary = "销售退货退款"
		}
	case src == "material_to_payable_pay":
		ap := s.subjectIDByCode("2202")
		debitSID = ap
		creditSID = cashSID
		if summary == "" {
			summary = "物料应付付款"
		}
	case src == "fund_transfer_out":
		// 单边无法完成；由 postFundTransferVoucher 处理
		return nil
	case req.Direction == "in":
		inc := s.subjectIDByCode("5001")
		debitSID = cashSID
		creditSID = inc
		if summary == "" {
			summary = "现金收入"
		}
	default:
		exp := s.subjectIDByCode("5601")
		if exp <= 0 {
			exp = s.subjectIDByCode("5401")
		}
		debitSID = exp
		creditSID = cashSID
		if summary == "" {
			summary = "现金支出"
		}
	}
	if debitSID <= 0 || creditSID <= 0 || debitSID == creditSID {
		return nil
	}
	cp := strings.TrimSpace(req.Counterparty)
	lineRemark := summary
	if cp != "" {
		lineRemark = summary + " · " + cp
	}
	_, err := s.insertPostedSimpleVoucher(req.BizDate, summary, src, req.SourceID, debitSID, creditSID, req.Amount, lineRemark)
	return err
}

func (s *Services) postFundTransferVoucher(transferID, fromID, toID int64, amount float64, bizDate string) error {
	fromSID := s.cashSubjectIDForFund(fromID)
	toSID := s.cashSubjectIDForFund(toID)
	if fromSID <= 0 || toSID <= 0 || fromSID == toSID {
		return nil
	}
	_, err := s.insertPostedSimpleVoucher(bizDate, "资金调拨", "fund_transfer", transferID, toSID, fromSID, amount, "资金调拨")
	return err
}

func (s *Services) postMaterialPayableRecognizeVoucher(docID int64, amount float64, bizDate, remark string) error {
	cost := s.subjectIDByCode("5401")
	if cost <= 0 {
		cost = s.subjectIDByCode("5601")
	}
	ap := s.subjectIDByCode("2202")
	if cost <= 0 || ap <= 0 {
		return api.Fail("SUBJECT_REQUIRED")
	}
	sum := remark
	if sum == "" {
		sum = "物料转应付"
	}
	_, err := s.insertPostedSimpleVoucher(bizDate, sum, "material_to_payable", docID, cost, ap, amount, sum)
	return err
}

func (s *Services) insertLedgerDated(accountID, subjectID int64, dir string, amount float64, counterparty, srcType string, srcID int64, remark, bizDate string) (int64, error) {
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	docNo := finDocNo("LE")
	res, err := s.DB.Exec(`INSERT INTO fin_ledger_entry(doc_no, account_id, subject_id, direction, amount, biz_date, counterparty, source_doc_type, source_doc_id, remark)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, docNo, nullInt(accountID), nullInt(subjectID), dir, amount, bizDate, counterparty, srcType, nullInt(srcID), remark)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func failToJSON(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	if be, ok := err.(*api.BusinessError); ok {
		api.FailJSON(c, be.Msg)
		return true
	}
	api.FailJSON(c, err.Error())
	return true
}

func (s *Services) postFarmerSettlementCash(id, fundAccountID int64, transferNo string) error {
	s.ensureFinanceCashColumns()
	var status string
	var amt float64
	var farmerName string
	err := s.DB.QueryRow(`SELECT s.status, s.amount, COALESCE(f.name,'')
		FROM pur_farmer_settlement s LEFT JOIN pur_farmer f ON f.id=s.farmer_id WHERE s.id=?`, id).
		Scan(&status, &amt, &farmerName)
	if err == sql.ErrNoRows {
		return api.Fail("NOT_FOUND")
	}
	if err != nil {
		return err
	}
	if status == "settle_paid" || status == "paid" {
		return api.Fail("ALREADY_PAID")
	}
	cp := farmerName
	if cp == "" {
		cp = fmt.Sprintf("farmer:%d", id)
	}
	remark := "农户货款"
	if transferNo != "" {
		remark = "农户货款 " + transferNo
	}
	_, err = s.postCash(postCashReq{
		AccountID:    fundAccountID,
		Direction:    "out",
		Amount:       amt,
		Counterparty: cp,
		SourceType:   "farmer_settlement",
		SourceID:     id,
		Remark:       remark,
		Category:     "农户货款",
	})
	if err != nil {
		return err
	}
	acc, _ := s.resolveFundAccountID(fundAccountID)
	_, _ = s.DB.Exec(`UPDATE pur_farmer_settlement SET fund_account_id=? WHERE id=?`, acc, id)
	return nil
}

func (s *Services) applyWriteoffToOrders(writeoffID int64) {
	rows, err := s.DB.Query(`SELECT sales_order_id, amount FROM fin_receipt_writeoff_line WHERE writeoff_id=?`, writeoffID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var oid int64
		var amt float64
		if err := rows.Scan(&oid, &amt); err != nil || oid <= 0 {
			continue
		}
		_, _ = s.DB.Exec(`UPDATE sl_sales_order SET received_amount=COALESCE(received_amount,0)+? WHERE id=?`, amt, oid)
	}
}

func (s *Services) customerHasConfirmedWriteoff(customerID int64) bool {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM fin_receipt_writeoff WHERE customer_id=? AND status='confirmed'`, customerID).Scan(&n)
	return n > 0
}

func bindFundAccountID(body map[string]interface{}) int64 {
	n, _ := asInt64(body["fund_account_id"])
	return n
}
