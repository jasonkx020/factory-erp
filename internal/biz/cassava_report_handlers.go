package biz

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/persistence/sqlutil"
)

func (s *Services) reportFarmerPayables(c *gin.Context) bool {
	pageNum, pageSize := sqlutil.Page(c)
	status := strings.TrimSpace(c.Query("status"))
	where := `WHERE COALESCE(s.status,'') NOT IN ('void','cancelled')`
	args := []interface{}{}
	if status != "" {
		where += ` AND s.status=?`
		args = append(args, status)
	} else {
		where += ` AND COALESCE(s.status,'') NOT IN ('settle_paid','paid')`
	}
	if bd := strings.TrimSpace(c.Query("biz_date")); bd != "" {
		where += ` AND COALESCE(NULLIF(s.biz_date,''), w.biz_date, LEFT(COALESCE(s.created_at,''),10))=?`
		args = append(args, bd)
	}
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pur_farmer_settlement s
		LEFT JOIN pur_weigh_ticket w ON w.id=s.weigh_ticket_id `+where, args...).Scan(&total)
	args = append(args, pageSize, (pageNum-1)*pageSize)
	rows, err := s.DB.Query(`SELECT s.id, COALESCE(s.doc_no,''), COALESCE(s.weigh_ticket_id,0), COALESCE(s.amount,0),
		COALESCE(s.status,''), COALESCE(s.created_at,''),
		COALESCE(w.doc_no,''), COALESCE(NULLIF(s.biz_date,''), w.biz_date, ''), COALESCE(NULLIF(s.net_weight,0), w.net_weight, 0),
		COALESCE(NULLIF(s.supplier_id,0), NULLIF(w.supplier_id,0), s.farmer_id, 0),
		COALESCE(NULLIF(TRIM(sup.name),''), NULLIF(TRIM(f.name),''), NULLIF(TRIM(w.party_name),''), '')
		FROM pur_farmer_settlement s
		LEFT JOIN pur_weigh_ticket w ON w.id=s.weigh_ticket_id
		LEFT JOIN pur_supplier sup ON sup.id=COALESCE(NULLIF(s.supplier_id,0), NULLIF(w.supplier_id,0), s.farmer_id)
		LEFT JOIN pur_farmer f ON f.id=COALESCE(NULLIF(s.farmer_id,0), w.farmer_id)
		`+where+` ORDER BY s.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	var amount float64
	for rows.Next() {
		var id, ticketID, partyID int64
		var docNo, st, created, weighNo, bizDate, partyName string
		var amt, net float64
		_ = rows.Scan(&id, &docNo, &ticketID, &amt, &st, &created, &weighNo, &bizDate, &net, &partyID, &partyName)
		amount += amt
		list = append(list, gin.H{
			"id": id, "doc_no": docNo, "weigh_ticket_id": ticketID, "weigh_doc_no": weighNo,
			"amount": amt, "status": st, "created_at": created, "biz_date": bizDate,
			"net_weight": net, "party_id": partyID, "party_name": partyName,
		})
	}
	pendingAmt := s.queryFloat(`SELECT COALESCE(SUM(amount),0) FROM pur_farmer_settlement
		WHERE COALESCE(status,'') NOT IN ('settle_paid','paid','void','cancelled')`)
	api.OK(c, gin.H{
		"list": list, "total": total, "page_num": pageNum, "page_size": pageSize,
		"summary": gin.H{"pending_amount": pendingAmt, "page_amount": amount, "pending_count": total},
	})
	return true
}

func (s *Services) reportPieceworkDaySettle(c *gin.Context) bool {
	bizDate := strings.TrimSpace(c.Query("biz_date"))
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	rows, err := s.DB.Query(`SELECT s.worker_id, COALESCE(e.name,''), COALESCE(e.emp_type,''), s.process_id, COALESCE(p.name,''),
		COALESCE(SUM(s.qty),0), COALESCE(SUM(s.amount),0)
		FROM pd_piecework_summary s
		LEFT JOIN hr_employee e ON e.id=s.worker_id
		LEFT JOIN pd_process p ON p.id=s.process_id
		WHERE LEFT(COALESCE(s.biz_date,''),10)=?
		GROUP BY s.worker_id, e.name, e.emp_type, s.process_id, p.name
		ORDER BY e.name, s.process_id`, bizDate)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	var qty, amount float64
	for rows.Next() {
		var workerID, processID int64
		var name, empType, processName string
		var q, amt float64
		_ = rows.Scan(&workerID, &name, &empType, &processID, &processName, &q, &amt)
		qty += q
		amount += amt
		list = append(list, gin.H{
			"worker_id": workerID, "worker_name": name, "emp_type": empType,
			"process_id": processID, "process_name": processName,
			"qty": q, "amount": amt,
		})
	}
	api.OK(c, gin.H{
		"biz_date": bizDate, "list": list, "total": len(list),
		"summary": gin.H{"qty": qty, "amount": amount, "rows": len(list)},
	})
	return true
}
