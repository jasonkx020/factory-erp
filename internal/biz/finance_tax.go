package biz

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

type finTaxProfile struct {
	ID                 int64   `json:"id"`
	TaxpayerType       string  `json:"taxpayer_type"`
	TaxNo              string  `json:"tax_no"`
	InvoiceTitle       string  `json:"invoice_title"`
	AddressPhone       string  `json:"address_phone"`
	BankAccount        string  `json:"bank_account"`
	SmallLevyRate      float64 `json:"small_levy_rate"`
	DefaultOutputRate  float64 `json:"default_output_rate"`
	UpdatedAt          string  `json:"updated_at"`
}

func (s *Services) ensureFinanceTaxSchema() {
	// PostgreSQL DDL（与 migrations/erp/upgrades/v1.0.37_fin_tax_vat.sql 对齐）
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS fin_tax_profile (
  id BIGSERIAL PRIMARY KEY,
  taxpayer_type TEXT NOT NULL DEFAULT 'small',
  tax_no TEXT, invoice_title TEXT, address_phone TEXT, bank_account TEXT,
  small_levy_rate DOUBLE PRECISION NOT NULL DEFAULT 0.01,
  default_output_rate DOUBLE PRECISION NOT NULL DEFAULT 0.13,
  updated_at TEXT NOT NULL DEFAULT NOW())`,
		`CREATE TABLE IF NOT EXISTS fin_invoice_line (
  id BIGSERIAL PRIMARY KEY,
  invoice_id BIGINT NOT NULL,
  item_name TEXT NOT NULL DEFAULT '',
  qty DOUBLE PRECISION NOT NULL DEFAULT 0, price DOUBLE PRECISION NOT NULL DEFAULT 0,
  amount_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0, tax_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  tax DOUBLE PRECISION NOT NULL DEFAULT 0, amount_inc_tax DOUBLE PRECISION NOT NULL DEFAULT 0)`,
		`CREATE TABLE IF NOT EXISTS fin_vat_period (
  id BIGSERIAL PRIMARY KEY,
  period TEXT NOT NULL UNIQUE,
  taxpayer_type TEXT NOT NULL DEFAULT 'small',
  output_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0, output_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  input_tax DOUBLE PRECISION NOT NULL DEFAULT 0, input_certified DOUBLE PRECISION NOT NULL DEFAULT 0,
  input_transfer_out DOUBLE PRECISION NOT NULL DEFAULT 0, payable_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  worksheet_json TEXT, status TEXT NOT NULL DEFAULT 'draft',
  generated_at TEXT NOT NULL DEFAULT NOW())`,
	}
	for _, stmt := range stmts {
		if _, err := s.DB.Exec(stmt); err != nil {
			// 忽略已存在；其它错误下次请求仍会重试
			_ = err
		}
	}
	for _, col := range []string{
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS tax_rate DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS amount_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS amount_inc_tax DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS invoice_type TEXT NOT NULL DEFAULT 'vat_normal'`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS certify_status TEXT NOT NULL DEFAULT 'none'`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS certify_period TEXT`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS source_doc_type TEXT`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS source_doc_id BIGINT`,
		`ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS voucher_id BIGINT`,
	} {
		_, _ = s.DB.Exec(col)
	}
	_, _ = s.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_fin_invoice_line_inv ON fin_invoice_line(invoice_id)`)
	s.ensureFinTaxSubjects()
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM fin_tax_profile`).Scan(&n)
	if n == 0 {
		_, _ = s.DB.Exec(`INSERT INTO fin_tax_profile(taxpayer_type, small_levy_rate, default_output_rate) VALUES('small',0.01,0.13)`)
	}
}

func (s *Services) ensureFinTaxSubjects() {
	for _, row := range [][3]string{
		{"2221", "应交税费", "liability"},
		{"222101", "应交增值税", "liability"},
		{"22210101", "进项税额", "liability"},
		{"22210102", "销项税额", "liability"},
		{"22210103", "已交税金", "liability"},
		{"22210104", "进项税额转出", "liability"},
		{"222102", "应交增值税(小规模)", "liability"},
		{"3001", "实收资本", "equity"},
		{"3103", "本年利润", "equity"},
		{"3104", "利润分配", "equity"},
		{"5051", "其他业务收入", "income"},
		{"5402", "其他业务成本", "expense"},
	} {
		var id int64
		_ = s.DB.QueryRow(`SELECT id FROM fin_account_subject WHERE code=?`, row[0]).Scan(&id)
		if id == 0 {
			_, _ = s.DB.Exec(`INSERT INTO fin_account_subject(code, name, subject_type, status) VALUES(?,?,?,'active')`,
				row[0], row[1], row[2])
		}
	}
}

func (s *Services) loadFinTaxProfile() finTaxProfile {
	s.ensureFinanceTaxSchema()
	p := finTaxProfile{TaxpayerType: "small", SmallLevyRate: 0.01, DefaultOutputRate: 0.13}
	_ = s.DB.QueryRow(`SELECT id, COALESCE(taxpayer_type,'small'), COALESCE(tax_no,''), COALESCE(invoice_title,''),
		COALESCE(address_phone,''), COALESCE(bank_account,''), COALESCE(small_levy_rate,0.01),
		COALESCE(default_output_rate,0.13), COALESCE(updated_at,'')
		FROM fin_tax_profile ORDER BY id LIMIT 1`).Scan(
		&p.ID, &p.TaxpayerType, &p.TaxNo, &p.InvoiceTitle, &p.AddressPhone, &p.BankAccount,
		&p.SmallLevyRate, &p.DefaultOutputRate, &p.UpdatedAt)
	if p.TaxpayerType != "general" {
		p.TaxpayerType = "small"
	}
	if p.SmallLevyRate <= 0 {
		p.SmallLevyRate = 0.01
	}
	if p.DefaultOutputRate <= 0 {
		p.DefaultOutputRate = 0.13
	}
	return p
}

func (s *Services) handleFinTaxProfile(c *gin.Context, method, action string) bool {
	s.ensureFinanceTaxSchema()
	switch {
	case method == "GET" || action == "list" || action == "get":
		p := s.loadFinTaxProfile()
		api.OK(c, gin.H{"list": []finTaxProfile{p}, "total": 1, "item": p})
		return true
	case method == "PUT" || method == "POST" || action == "replace" || action == "update" || action == "create":
		body := bindBody(c)
		p := s.loadFinTaxProfile()
		tt := strOrDef(body["taxpayer_type"], p.TaxpayerType)
		if tt != "general" {
			tt = "small"
		}
		levy, _ := asFloat(body["small_levy_rate"])
		if levy <= 0 {
			levy = p.SmallLevyRate
		}
		outRate, _ := asFloat(body["default_output_rate"])
		if outRate <= 0 {
			outRate = p.DefaultOutputRate
		}
		now := time.Now().Format("2006-01-02 15:04:05")
		if p.ID > 0 {
			_, _ = s.DB.Exec(`UPDATE fin_tax_profile SET taxpayer_type=?, tax_no=?, invoice_title=?, address_phone=?,
				bank_account=?, small_levy_rate=?, default_output_rate=?, updated_at=? WHERE id=?`,
				tt, strOr(body["tax_no"]), strOr(body["invoice_title"]), strOr(body["address_phone"]),
				strOr(body["bank_account"]), levy, outRate, now, p.ID)
		} else {
			res, err := s.DB.Exec(`INSERT INTO fin_tax_profile(taxpayer_type, tax_no, invoice_title, address_phone, bank_account,
				small_levy_rate, default_output_rate, updated_at) VALUES(?,?,?,?,?,?,?,?)`,
				tt, strOr(body["tax_no"]), strOr(body["invoice_title"]), strOr(body["address_phone"]),
				strOr(body["bank_account"]), levy, outRate, now)
			if err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
			p.ID, _ = res.LastInsertId()
		}
		api.OK(c, s.loadFinTaxProfile())
		return true
	}
	return true
}

type invLineIn struct {
	ItemName     string
	Qty          float64
	Price        float64
	AmountExTax  float64
	TaxRate      float64
	Tax          float64
	AmountIncTax float64
}

func parseInvoiceLines(body map[string]interface{}, defaultRate float64) []invLineIn {
	raw, _ := body["lines"].([]interface{})
	out := make([]invLineIn, 0, len(raw))
	for _, it := range raw {
		m, _ := it.(map[string]interface{})
		if m == nil {
			continue
		}
		rate, _ := asFloat(m["tax_rate"])
		if rate <= 0 {
			rate = defaultRate
		}
		ex, _ := asFloat(m["amount_ex_tax"])
		qty, _ := asFloat(m["qty"])
		price, _ := asFloat(m["price"])
		if ex <= 0 && qty > 0 && price > 0 {
			ex = round2(qty * price)
		}
		tax, _ := asFloat(m["tax"])
		inc, _ := asFloat(m["amount_inc_tax"])
		if tax <= 0 && ex > 0 && rate > 0 {
			tax = round2(ex * rate)
		}
		if inc <= 0 {
			inc = round2(ex + tax)
		}
		name := strOr(m["item_name"])
		if name == "" {
			name = "商品"
		}
		out = append(out, invLineIn{
			ItemName: name, Qty: qty, Price: price,
			AmountExTax: ex, TaxRate: rate, Tax: tax, AmountIncTax: inc,
		})
	}
	return out
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (s *Services) replaceInvoiceLines(invoiceID int64, lines []invLineIn) (ex, tax, inc float64, err error) {
	_, _ = s.DB.Exec(`DELETE FROM fin_invoice_line WHERE invoice_id=?`, invoiceID)
	for _, ln := range lines {
		_, e := s.DB.Exec(`INSERT INTO fin_invoice_line(invoice_id, item_name, qty, price, amount_ex_tax, tax_rate, tax, amount_inc_tax)
			VALUES(?,?,?,?,?,?,?,?)`, invoiceID, ln.ItemName, ln.Qty, ln.Price, ln.AmountExTax, ln.TaxRate, ln.Tax, ln.AmountIncTax)
		if e != nil {
			return 0, 0, 0, e
		}
		ex += ln.AmountExTax
		tax += ln.Tax
		inc += ln.AmountIncTax
	}
	ex, tax, inc = round2(ex), round2(tax), round2(inc)
	return ex, tax, inc, nil
}

func (s *Services) loadInvoiceLines(invoiceID int64) []gin.H {
	rows, err := s.DB.Query(`SELECT id, item_name, qty, price, amount_ex_tax, tax_rate, tax, amount_inc_tax
		FROM fin_invoice_line WHERE invoice_id=? ORDER BY id`, invoiceID)
	if err != nil || rows == nil {
		return []gin.H{}
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var id int64
		var name string
		var qty, price, ex, rate, tax, inc float64
		_ = rows.Scan(&id, &name, &qty, &price, &ex, &rate, &tax, &inc)
		list = append(list, gin.H{
			"id": id, "item_name": name, "qty": qty, "price": price,
			"amount_ex_tax": ex, "tax_rate": rate, "tax": tax, "amount_inc_tax": inc,
		})
	}
	return list
}

func (s *Services) invoiceHeadMap(id int64) (gin.H, bool) {
	rows, err := s.DB.Query(`SELECT * FROM fin_invoice WHERE id=?`, id)
	if err != nil || rows == nil {
		return nil, false
	}
	defer rows.Close()
	list, _ := rowsToMaps(rows)
	if len(list) == 0 {
		return nil, false
	}
	m := list[0]
	m["lines"] = s.loadInvoiceLines(id)
	return m, true
}

// handleFinInvoicesTax extends invoice CRUD with lines / certify / post-voucher.
func (s *Services) handleFinInvoicesTax(c *gin.Context, method, openapiPath, action string) bool {
	s.ensureFinanceTaxSchema()
	if strings.Contains(openapiPath, "/post-voucher") || action == "action:post-voucher" {
		return s.finInvoicePostVoucher(c)
	}
	if strings.Contains(openapiPath, "/certify") || action == "action:certify" {
		return s.finInvoiceCertify(c)
	}
	profile := s.loadFinTaxProfile()
	defaultRate := profile.DefaultOutputRate
	if profile.TaxpayerType == "small" {
		defaultRate = profile.SmallLevyRate
	}

	switch action {
	case "list":
		return s.listDocTable(c, `SELECT i.*, COALESCE(v.doc_no,'') AS voucher_no
			FROM fin_invoice i LEFT JOIN fin_voucher v ON v.id=i.voucher_id`)
	case "get":
		id := paramID(c)
		m, ok := s.invoiceHeadMap(id)
		if !ok {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, m)
		return true
	case "create":
		body := bindBody(c)
		no := strOrDef(body["invoice_no"], finDocNo("INV"))
		dir := strOrDef(body["direction"], "out")
		invType := strOrDef(body["invoice_type"], "vat_normal")
		rate, _ := asFloat(body["tax_rate"])
		if rate <= 0 {
			rate = defaultRate
		}
		lines := parseInvoiceLines(body, rate)
		ex, tax, inc := 0.0, 0.0, 0.0
		if len(lines) > 0 {
			for _, ln := range lines {
				ex += ln.AmountExTax
				tax += ln.Tax
				inc += ln.AmountIncTax
			}
			ex, tax, inc = round2(ex), round2(tax), round2(inc)
		} else {
			amt, _ := asFloat(body["amount"])
			tax, _ = asFloat(body["tax"])
			ex, _ = asFloat(body["amount_ex_tax"])
			inc, _ = asFloat(body["amount_inc_tax"])
			if ex <= 0 && amt > 0 {
				if tax > 0 {
					ex = round2(amt - tax)
					inc = amt
				} else if rate > 0 {
					ex = round2(amt / (1 + rate))
					tax = round2(amt - ex)
					inc = amt
				} else {
					ex, inc = amt, amt
				}
			}
			if inc <= 0 {
				inc = round2(ex + tax)
			}
			if absf(inc-(ex+tax)) > 0.01 {
				api.FailJSON(c, "INVOICE_TAX_MISMATCH")
				return true
			}
		}
		if len(lines) > 0 && absf(inc-(ex+tax)) > 0.01 {
			api.FailJSON(c, "INVOICE_TAX_MISMATCH")
			return true
		}
		certStatus := "none"
		if dir == "in" && profile.TaxpayerType == "general" {
			certStatus = "pending"
		}
		res, err := s.DB.Exec(`INSERT INTO fin_invoice(invoice_no, direction, counterparty_id, counterparty_name,
			amount, tax, status, biz_date, tax_rate, amount_ex_tax, amount_inc_tax, invoice_type, certify_status,
			source_doc_type, source_doc_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			no, dir, nullInt64Or(body["counterparty_id"]), strOr(body["counterparty_name"]),
			inc, tax, strOrDef(body["status"], "draft"),
			strOrDef(body["biz_date"], time.Now().Format("2006-01-02")),
			rate, ex, inc, invType, certStatus,
			nullStr(strOr(body["source_doc_type"])), nullInt64Or(body["source_doc_id"]))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		if len(lines) > 0 {
			if _, _, _, err := s.replaceInvoiceLines(id, lines); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		m, _ := s.invoiceHeadMap(id)
		api.OK(c, m)
		return true
	case "update", "replace":
		id := paramID(c)
		body := bindBody(c)
		var voucherID int64
		_ = s.DB.QueryRow(`SELECT COALESCE(voucher_id,0) FROM fin_invoice WHERE id=?`, id).Scan(&voucherID)
		if voucherID > 0 {
			api.FailJSON(c, "INVOICE_POSTED")
			return true
		}
		rate, _ := asFloat(body["tax_rate"])
		if rate <= 0 {
			rate = defaultRate
		}
		lines := parseInvoiceLines(body, rate)
		ex, tax, inc := 0.0, 0.0, 0.0
		if len(lines) > 0 {
			var err error
			ex, tax, inc, err = s.replaceInvoiceLines(id, lines)
			if err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
			if absf(inc-(ex+tax)) > 0.01 {
				api.FailJSON(c, "INVOICE_TAX_MISMATCH")
				return true
			}
		} else {
			ex, _ = asFloat(body["amount_ex_tax"])
			tax, _ = asFloat(body["tax"])
			inc, _ = asFloat(body["amount_inc_tax"])
			amt, _ := asFloat(body["amount"])
			if ex <= 0 && amt > 0 {
				ex = round2(amt - tax)
				inc = amt
			}
			if inc <= 0 {
				inc = round2(ex + tax)
			}
		}
		_, _ = s.DB.Exec(`UPDATE fin_invoice SET
			amount=COALESCE(NULLIF(?,0),amount), tax=COALESCE(?,tax),
			status=COALESCE(NULLIF(?,''),status),
			counterparty_name=COALESCE(NULLIF(?,''),counterparty_name),
			tax_rate=COALESCE(NULLIF(?,0),tax_rate),
			amount_ex_tax=COALESCE(NULLIF(?,0),amount_ex_tax),
			amount_inc_tax=COALESCE(NULLIF(?,0),amount_inc_tax),
			invoice_type=COALESCE(NULLIF(?,''),invoice_type),
			biz_date=COALESCE(NULLIF(?,''),biz_date),
			direction=COALESCE(NULLIF(?,''),direction)
			WHERE id=?`,
			inc, nullFloat(tax), strOr(body["status"]), strOr(body["counterparty_name"]),
			rate, ex, inc, strOr(body["invoice_type"]), strOr(body["biz_date"]), strOr(body["direction"]), id)
		m, ok := s.invoiceHeadMap(id)
		if !ok {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, m)
		return true
	case "delete":
		id := paramID(c)
		var voucherID int64
		_ = s.DB.QueryRow(`SELECT COALESCE(voucher_id,0) FROM fin_invoice WHERE id=?`, id).Scan(&voucherID)
		if voucherID > 0 {
			api.FailJSON(c, "INVOICE_POSTED")
			return true
		}
		_, _ = s.DB.Exec(`DELETE FROM fin_invoice_line WHERE invoice_id=?`, id)
		_, _ = s.DB.Exec(`DELETE FROM fin_invoice WHERE id=?`, id)
		api.OK(c, gin.H{})
		return true
	}
	_ = method
	return true
}

func (s *Services) finInvoiceCertify(c *gin.Context) bool {
	s.ensureFinanceTaxSchema()
	id := paramID(c)
	profile := s.loadFinTaxProfile()
	if profile.TaxpayerType != "general" {
		api.FailJSON(c, "SMALL_TAXPAYER_NO_CERTIFY")
		return true
	}
	var dir, certStatus string
	var tax float64
	err := s.DB.QueryRow(`SELECT COALESCE(direction,''), COALESCE(certify_status,'none'), COALESCE(tax,0)
		FROM fin_invoice WHERE id=?`, id).Scan(&dir, &certStatus, &tax)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if dir != "in" {
		api.FailJSON(c, "ONLY_INPUT_CERTIFY")
		return true
	}
	if certStatus == "certified" {
		m, _ := s.invoiceHeadMap(id)
		api.OK(c, m)
		return true
	}
	body := bindBody(c)
	period := strOr(body["certify_period"])
	if period == "" {
		var bizDate string
		_ = s.DB.QueryRow(`SELECT COALESCE(biz_date,'') FROM fin_invoice WHERE id=?`, id).Scan(&bizDate)
		if len(bizDate) >= 7 {
			period = bizDate[:7]
		} else {
			period = time.Now().Format("2006-01")
		}
	}
	_, _ = s.DB.Exec(`UPDATE fin_invoice SET certify_status='certified', certify_period=? WHERE id=?`, period, id)
	m, _ := s.invoiceHeadMap(id)
	api.OK(c, m)
	return true
}

type vchLine struct {
	sid    int64
	debit  float64
	credit float64
	remark string
}

func (s *Services) insertPostedMultiVoucher(bizDate, summary, sourceType string, sourceID int64, lines []vchLine) (int64, error) {
	if len(lines) < 2 {
		return 0, api.Fail("VOUCHER_INVALID")
	}
	var sumD, sumC float64
	for _, ln := range lines {
		if ln.sid <= 0 {
			return 0, api.Fail("VOUCHER_INVALID")
		}
		sumD += ln.debit
		sumC += ln.credit
	}
	if absf(sumD-sumC) > 0.01 || sumD < 0.01 {
		return 0, api.Fail("VOUCHER_UNBALANCED")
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
	docNo := finDocNo("IV")
	res, err := s.DB.Exec(`INSERT INTO fin_voucher(doc_no, period, biz_date, status, summary, source_doc_type, source_doc_id, auto_generated)
		VALUES(?,?,?,'posted',?,?,?,1)`, docNo, period, bizDate, summary, nullStr(sourceType), nullInt(sourceID))
	if err != nil {
		return 0, err
	}
	vid, _ := res.LastInsertId()
	for _, ln := range lines {
		_, _ = s.DB.Exec(`INSERT INTO fin_voucher_line(voucher_id, subject_id, debit, credit, remark) VALUES(?,?,?,?,?)`,
			vid, ln.sid, ln.debit, ln.credit, ln.remark)
	}
	return vid, nil
}

func (s *Services) finInvoicePostVoucher(c *gin.Context) bool {
	s.ensureFinanceTaxSchema()
	id := paramID(c)
	profile := s.loadFinTaxProfile()
	var dir, bizDate, invNo, party string
	var ex, tax, inc, rate float64
	var voucherID int64
	var certStatus string
	err := s.DB.QueryRow(`SELECT COALESCE(direction,''), COALESCE(biz_date,''), COALESCE(invoice_no,''),
		COALESCE(counterparty_name,''), COALESCE(amount_ex_tax,0), COALESCE(tax,0), COALESCE(amount_inc_tax,0),
		COALESCE(tax_rate,0), COALESCE(voucher_id,0), COALESCE(certify_status,'none')
		FROM fin_invoice WHERE id=?`, id).Scan(
		&dir, &bizDate, &invNo, &party, &ex, &tax, &inc, &rate, &voucherID, &certStatus)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if voucherID > 0 {
		m, _ := s.invoiceHeadMap(id)
		api.OK(c, gin.H{"id": id, "voucher_id": voucherID, "idempotent": true, "invoice": m})
		return true
	}
	if exist := s.existingAutoVoucherID("invoice", id); exist > 0 {
		_, _ = s.DB.Exec(`UPDATE fin_invoice SET voucher_id=?, status='posted' WHERE id=?`, exist, id)
		m, _ := s.invoiceHeadMap(id)
		api.OK(c, gin.H{"id": id, "voucher_id": exist, "idempotent": true, "invoice": m})
		return true
	}
	if ex <= 0 && inc > 0 {
		ex = round2(inc - tax)
	}
	if tax < 0 {
		tax = 0
	}
	if inc <= 0 {
		inc = round2(ex + tax)
	}
	ar := s.subjectIDByCode("1122")
	ap := s.subjectIDByCode("2202")
	income := s.subjectIDByCode("5001")
	cost := s.subjectIDByCode("5401")
	if cost <= 0 {
		cost = s.subjectIDByCode("5601")
	}
	outputTax := s.subjectIDByCode("22210102")
	inputTax := s.subjectIDByCode("22210101")
	smallVAT := s.subjectIDByCode("222102")
	if smallVAT <= 0 {
		smallVAT = s.subjectIDByCode("222101")
	}
	remark := "发票 " + invNo
	if party != "" {
		remark += " / " + party
	}
	var lines []vchLine
	switch {
	case dir == "out" && profile.TaxpayerType == "general":
		if ar <= 0 || income <= 0 || outputTax <= 0 {
			api.FailJSON(c, "TAX_SUBJECT_MISSING")
			return true
		}
		lines = []vchLine{
			{sid: ar, debit: inc, remark: remark},
			{sid: income, credit: ex, remark: remark},
			{sid: outputTax, credit: tax, remark: remark},
		}
		if tax < 0.005 {
			lines = []vchLine{
				{sid: ar, debit: ex, remark: remark},
				{sid: income, credit: ex, remark: remark},
			}
		}
	case dir == "out" && profile.TaxpayerType == "small":
		levy := tax
		if levy < 0.005 && rate > 0 {
			levy = round2(ex * rate)
		}
		if levy < 0.005 {
			levy = round2(ex * profile.SmallLevyRate)
		}
		exAdj := round2(inc - levy)
		if ar <= 0 || income <= 0 || smallVAT <= 0 {
			api.FailJSON(c, "TAX_SUBJECT_MISSING")
			return true
		}
		lines = []vchLine{
			{sid: ar, debit: inc, remark: remark},
			{sid: income, credit: exAdj, remark: remark},
			{sid: smallVAT, credit: levy, remark: remark},
		}
		if levy < 0.005 {
			lines = []vchLine{
				{sid: ar, debit: ex, remark: remark},
				{sid: income, credit: ex, remark: remark},
			}
		}
	case dir == "in" && profile.TaxpayerType == "general":
		if certStatus != "certified" {
			api.FailJSON(c, "INPUT_NOT_CERTIFIED")
			return true
		}
		if ap <= 0 || cost <= 0 {
			api.FailJSON(c, "TAX_SUBJECT_MISSING")
			return true
		}
		if tax >= 0.005 && inputTax > 0 {
			lines = []vchLine{
				{sid: cost, debit: ex, remark: remark},
				{sid: inputTax, debit: tax, remark: remark},
				{sid: ap, credit: inc, remark: remark},
			}
		} else {
			lines = []vchLine{
				{sid: cost, debit: inc, remark: remark},
				{sid: ap, credit: inc, remark: remark},
			}
		}
	case dir == "in":
		// 小规模进项不抵扣：只登记费用/成本，不进进项税科目
		if ap <= 0 || cost <= 0 {
			api.FailJSON(c, "TAX_SUBJECT_MISSING")
			return true
		}
		lines = []vchLine{
			{sid: cost, debit: inc, remark: remark},
			{sid: ap, credit: inc, remark: remark},
		}
	default:
		api.FailJSON(c, "INVALID_DIRECTION")
		return true
	}
	vid, err := s.insertPostedMultiVoucher(bizDate, "发票过账 "+invNo, "invoice", id, lines)
	if err != nil {
		if be, ok := err.(*api.BusinessError); ok {
			api.FailJSON(c, be.Msg)
			return true
		}
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	_, _ = s.DB.Exec(`UPDATE fin_invoice SET voucher_id=?, status='posted' WHERE id=?`, vid, id)
	m, _ := s.invoiceHeadMap(id)
	api.OK(c, gin.H{"id": id, "voucher_id": vid, "invoice": m})
	return true
}

func (s *Services) handleFinVATPeriods(c *gin.Context, method, openapiPath, action string) bool {
	s.ensureFinanceTaxSchema()
	if strings.Contains(openapiPath, "/generate") || action == "action:generate" || (method == "POST" && action == "create" && strings.Contains(openapiPath, "generate")) {
		return s.finVATGenerate(c)
	}
	if strings.Contains(openapiPath, "/export") || action == "action:export" {
		return s.finVATExport(c)
	}
	switch action {
	case "list":
		return s.listDocTable(c, `SELECT * FROM fin_vat_period`)
	case "get":
		return s.getSimpleRow(c, `SELECT * FROM fin_vat_period WHERE id=?`, paramID(c))
	}
	_ = method
	return true
}

func (s *Services) finVATGenerateInline(period string) (gin.H, error) {
	if period == "" {
		period = time.Now().Format("2006-01")
	}
	if len(period) > 7 {
		period = period[:7]
	}
	profile := s.loadFinTaxProfile()
	prefix := period + "%"

	var outputEx, outputTax float64
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(amount_ex_tax),0), COALESCE(SUM(tax),0) FROM fin_invoice
		WHERE direction='out' AND COALESCE(voucher_id,0)>0 AND biz_date LIKE ?`, prefix).Scan(&outputEx, &outputTax)

	var inputTax, inputCertified, inputTransfer float64
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(tax),0) FROM fin_invoice
		WHERE direction='in' AND COALESCE(voucher_id,0)>0 AND biz_date LIKE ?`, prefix).Scan(&inputTax)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(tax),0) FROM fin_invoice
		WHERE direction='in' AND certify_status='certified' AND (certify_period=? OR (certify_period IS NULL AND biz_date LIKE ?))`,
		period, prefix).Scan(&inputCertified)

	var payable float64
	ws := gin.H{}
	if profile.TaxpayerType == "general" {
		payable = round2(outputTax - inputCertified + inputTransfer)
		ws = gin.H{
			"form": "增值税纳税申报表（一般纳税人·简化主表）",
			"disclaimer": "辅助申报底稿，非税局认证开票/申报软件；请人工登录电子税务局填报。",
			"taxpayer_type": "general",
			"period": period,
			"lines": []gin.H{
				{"code": "1", "name": "销项不含税销售额", "amount": outputEx},
				{"code": "11", "name": "销项税额", "amount": outputTax},
				{"code": "12", "name": "进项税额（已认证）", "amount": inputCertified},
				{"code": "14", "name": "进项税额转出", "amount": inputTransfer},
				{"code": "19", "name": "应纳税额", "amount": payable},
				{"code": "24", "name": "本期应纳税额合计", "amount": payable},
			},
			"output_ex_tax": outputEx, "output_tax": outputTax,
			"input_tax": inputTax, "input_certified": inputCertified,
			"input_transfer_out": inputTransfer, "payable_tax": payable,
		}
	} else {
		levyRate := profile.SmallLevyRate
		payable = round2(outputEx * levyRate)
		if outputTax > 0.005 {
			payable = round2(outputTax)
		}
		ws = gin.H{
			"form": "增值税纳税申报表（小规模纳税人·简化主表）",
			"disclaimer": "辅助申报底稿，非税局认证开票/申报软件；请人工登录电子税务局填报。",
			"taxpayer_type": "small",
			"period": period,
			"levy_rate": levyRate,
			"lines": []gin.H{
				{"code": "1", "name": "应征增值税不含税销售额", "amount": outputEx},
				{"code": "2", "name": "增值税应纳税额（征收额）", "amount": payable},
				{"code": "21", "name": "本期应纳税额", "amount": payable},
			},
			"output_ex_tax": outputEx, "output_tax": outputTax,
			"input_tax": inputTax, "input_certified": 0,
			"input_transfer_out": 0, "payable_tax": payable,
		}
		inputCertified = 0
	}
	b, _ := json.Marshal(ws)
	now := time.Now().Format("2006-01-02 15:04:05")
	var existID int64
	_ = s.DB.QueryRow(`SELECT id FROM fin_vat_period WHERE period=?`, period).Scan(&existID)
	if existID > 0 {
		_, err := s.DB.Exec(`UPDATE fin_vat_period SET taxpayer_type=?, output_ex_tax=?, output_tax=?, input_tax=?,
			input_certified=?, input_transfer_out=?, payable_tax=?, worksheet_json=?, status='generated', generated_at=? WHERE id=?`,
			profile.TaxpayerType, outputEx, outputTax, inputTax, inputCertified, inputTransfer, payable, string(b), now, existID)
		if err != nil {
			return nil, err
		}
	} else {
		res, err := s.DB.Exec(`INSERT INTO fin_vat_period(period, taxpayer_type, output_ex_tax, output_tax, input_tax,
			input_certified, input_transfer_out, payable_tax, worksheet_json, status, generated_at)
			VALUES(?,?,?,?,?,?,?,?,?,'generated',?)`,
			period, profile.TaxpayerType, outputEx, outputTax, inputTax, inputCertified, inputTransfer, payable, string(b), now)
		if err != nil {
			return nil, err
		}
		existID, _ = res.LastInsertId()
	}
	return gin.H{
		"id": existID, "period": period, "taxpayer_type": profile.TaxpayerType,
		"output_ex_tax": outputEx, "output_tax": outputTax,
		"input_tax": inputTax, "input_certified": inputCertified,
		"input_transfer_out": inputTransfer, "payable_tax": payable,
		"worksheet": ws, "status": "generated",
	}, nil
}

func (s *Services) finVATGenerate(c *gin.Context) bool {
	body := bindBody(c)
	period := strOr(body["period"])
	out, err := s.finVATGenerateInline(period)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	api.OK(c, out)
	return true
}

func (s *Services) finVATExport(c *gin.Context) bool {
	period := c.Query("period")
	if period == "" {
		body := bindBody(c)
		period = strOr(body["period"])
	}
	if period == "" {
		id := paramID(c)
		_ = s.DB.QueryRow(`SELECT period FROM fin_vat_period WHERE id=?`, id).Scan(&period)
	}
	if period == "" {
		api.FailJSON(c, "PERIOD_REQUIRED")
		return true
	}
	var raw string
	var payable float64
	_ = s.DB.QueryRow(`SELECT COALESCE(worksheet_json,''), COALESCE(payable_tax,0) FROM fin_vat_period WHERE period=?`, period).Scan(&raw, &payable)
	if raw == "" {
		if _, err := s.finVATGenerateInline(period); err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		_ = s.DB.QueryRow(`SELECT COALESCE(worksheet_json,''), COALESCE(payable_tax,0) FROM fin_vat_period WHERE period=?`, period).Scan(&raw, &payable)
		if raw == "" {
			api.FailJSON(c, "VAT_NOT_GENERATED")
			return true
		}
	}
	var ws map[string]interface{}
	_ = json.Unmarshal([]byte(raw), &ws)
	lines, _ := ws["lines"].([]interface{})
	var sb strings.Builder
	sb.WriteString("栏次,项目,金额\n")
	for _, it := range lines {
		m, _ := it.(map[string]interface{})
		if m == nil {
			continue
		}
		sb.WriteString(fmt.Sprintf("%v,%v,%v\n", m["code"], m["name"], m["amount"]))
	}
	sb.WriteString(fmt.Sprintf("备注,辅助申报底稿非税局认证软件,应纳税额=%v\n", payable))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="vat_worksheet_%s.csv"`, period))
	c.String(200, "\uFEFF"+sb.String())
	return true
}

func (s *Services) handleFinVATReconcile(c *gin.Context) bool {
	s.ensureFinanceTaxSchema()
	period := c.Query("period")
	if period == "" {
		period = time.Now().Format("2006-01")
	}
	if len(period) > 7 {
		period = period[:7]
	}
	prefix := period + "%"
	profile := s.loadFinTaxProfile()

	var invOutTax, invInTax, invInCert float64
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(tax),0) FROM fin_invoice WHERE direction='out' AND biz_date LIKE ?`, prefix).Scan(&invOutTax)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(tax),0) FROM fin_invoice WHERE direction='in' AND biz_date LIKE ?`, prefix).Scan(&invInTax)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(tax),0) FROM fin_invoice WHERE direction='in' AND certify_status='certified'
		AND (certify_period=? OR biz_date LIKE ?)`, period, prefix).Scan(&invInCert)

	outputSID := s.subjectIDByCode("22210102")
	inputSID := s.subjectIDByCode("22210101")
	smallSID := s.subjectIDByCode("222102")
	var vchOut, vchIn float64
	if profile.TaxpayerType == "general" {
		if outputSID > 0 {
			_ = s.DB.QueryRow(`SELECT COALESCE(SUM(l.credit-l.debit),0) FROM fin_voucher_line l
				JOIN fin_voucher v ON v.id=l.voucher_id
				WHERE l.subject_id=? AND v.status='posted' AND v.period=?`, outputSID, period).Scan(&vchOut)
		}
		if inputSID > 0 {
			_ = s.DB.QueryRow(`SELECT COALESCE(SUM(l.debit-l.credit),0) FROM fin_voucher_line l
				JOIN fin_voucher v ON v.id=l.voucher_id
				WHERE l.subject_id=? AND v.status='posted' AND v.period=?`, inputSID, period).Scan(&vchIn)
		}
	} else if smallSID > 0 {
		_ = s.DB.QueryRow(`SELECT COALESCE(SUM(l.credit-l.debit),0) FROM fin_voucher_line l
			JOIN fin_voucher v ON v.id=l.voucher_id
			WHERE l.subject_id=? AND v.status='posted' AND v.period=?`, smallSID, period).Scan(&vchOut)
	}

	diffs := []gin.H{}
	outDiff := round2(invOutTax - vchOut)
	if absf(outDiff) > 0.01 {
		diffs = append(diffs, gin.H{"side": "output", "invoice_tax": invOutTax, "voucher_tax": vchOut, "diff": outDiff})
	}
	inCompare := invInTax
	if profile.TaxpayerType == "general" {
		inCompare = invInCert
	}
	inDiff := round2(inCompare - vchIn)
	if profile.TaxpayerType == "general" && absf(inDiff) > 0.01 {
		diffs = append(diffs, gin.H{"side": "input", "invoice_tax": inCompare, "voucher_tax": vchIn, "diff": inDiff})
	}

	// per-invoice missing voucher
	rows, _ := s.DB.Query(`SELECT id, invoice_no, direction, COALESCE(tax,0), COALESCE(voucher_id,0), COALESCE(certify_status,'')
		FROM fin_invoice WHERE biz_date LIKE ? ORDER BY id`, prefix)
	items := []gin.H{}
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, vid int64
			var no, dir, cert string
			var tax float64
			_ = rows.Scan(&id, &no, &dir, &tax, &vid, &cert)
			flag := ""
			if vid == 0 {
				flag = "no_voucher"
			}
			if dir == "in" && profile.TaxpayerType == "general" && cert != "certified" {
				if flag != "" {
					flag += ","
				}
				flag += "uncertified"
			}
			if flag != "" {
				items = append(items, gin.H{"invoice_id": id, "invoice_no": no, "direction": dir, "tax": tax, "flag": flag})
			}
		}
	}
	api.OK(c, gin.H{
		"period": period, "taxpayer_type": profile.TaxpayerType,
		"invoice_output_tax": invOutTax, "voucher_output_tax": vchOut,
		"invoice_input_tax": invInTax, "invoice_input_certified": invInCert, "voucher_input_tax": vchIn,
		"diffs": diffs, "issues": items, "matched": len(diffs) == 0 && len(items) == 0,
	})
	return true
}

func (s *Services) handleFinTrialBalance(c *gin.Context) bool {
	s.ensureFinanceTaxSchema()
	period := c.Query("period")
	if period == "" {
		period = time.Now().Format("2006-01")
	}
	if len(period) > 7 {
		period = period[:7]
	}
	rows, err := s.DB.Query(`SELECT s.id, s.code, s.name, s.subject_type,
		COALESCE(SUM(l.debit),0) AS debit, COALESCE(SUM(l.credit),0) AS credit
		FROM fin_account_subject s
		LEFT JOIN fin_voucher_line l ON l.subject_id=s.id
		LEFT JOIN fin_voucher v ON v.id=l.voucher_id AND v.status='posted' AND v.period=?
		GROUP BY s.id, s.code, s.name, s.subject_type
		HAVING COALESCE(SUM(l.debit),0)<>0 OR COALESCE(SUM(l.credit),0)<>0
		ORDER BY s.code`, period)
	list := []gin.H{}
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id int64
			var code, name, st string
			var debit, credit float64
			_ = rows.Scan(&id, &code, &name, &st, &debit, &credit)
			list = append(list, gin.H{
				"subject_id": id, "code": code, "name": name, "subject_type": st,
				"debit": round2(debit), "credit": round2(credit), "balance": round2(debit - credit),
			})
		}
	}
	api.OK(c, gin.H{"period": period, "list": list, "total": len(list)})
	return true
}

func (s *Services) handleFinJournal(c *gin.Context) bool {
	period := c.Query("period")
	if period == "" {
		period = time.Now().Format("2006-01")
	}
	if len(period) > 7 {
		period = period[:7]
	}
	rows, err := s.DB.Query(`SELECT v.id, v.doc_no, v.biz_date, v.summary, COALESCE(v.auto_generated,0),
		COALESCE(v.source_doc_type,''), COALESCE(v.source_doc_id,0),
		s.code, s.name, l.debit, l.credit, COALESCE(l.remark,''),
		COALESCE((SELECT invoice_no FROM fin_invoice WHERE voucher_id=v.id LIMIT 1),'') AS invoice_no
		FROM fin_voucher v
		JOIN fin_voucher_line l ON l.voucher_id=v.id
		JOIN fin_account_subject s ON s.id=l.subject_id
		WHERE v.status='posted' AND v.period=?
		ORDER BY v.biz_date, v.id, l.id`, period)
	list := []gin.H{}
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var vid, srcID, auto int64
			var docNo, bizDate, summary, srcType, code, name, remark, invNo string
			var debit, credit float64
			_ = rows.Scan(&vid, &docNo, &bizDate, &summary, &auto, &srcType, &srcID, &code, &name, &debit, &credit, &remark, &invNo)
			list = append(list, gin.H{
				"voucher_id": vid, "doc_no": docNo, "biz_date": bizDate, "summary": summary,
				"auto_generated": auto, "source_doc_type": srcType, "source_doc_id": srcID,
				"subject_code": code, "subject_name": name, "debit": debit, "credit": credit,
				"remark": remark, "invoice_no": invNo,
			})
		}
	}
	api.OK(c, gin.H{"period": period, "list": list, "total": len(list)})
	return true
}

func (s *Services) finTaxMonthWarnings(year, month int64) gin.H {
	prefix := fmt.Sprintf("%04d-%02d", year, month)
	profile := s.loadFinTaxProfile()
	var uncertified, noVoucher int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM fin_invoice WHERE direction='in' AND biz_date LIKE ?
		AND certify_status IN ('pending','none') AND COALESCE(voucher_id,0)=0`, prefix+"%").Scan(&uncertified)
	if profile.TaxpayerType == "general" {
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM fin_invoice WHERE direction='in' AND biz_date LIKE ?
			AND certify_status!='certified'`, prefix+"%").Scan(&uncertified)
	} else {
		uncertified = 0
	}
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM fin_invoice WHERE biz_date LIKE ? AND COALESCE(voucher_id,0)=0`, prefix+"%").Scan(&noVoucher)
	return gin.H{
		"uncertified_input": uncertified,
		"invoice_no_voucher": noVoucher,
		"taxpayer_type": profile.TaxpayerType,
		"warn": uncertified > 0 || noVoucher > 0,
	}
}
