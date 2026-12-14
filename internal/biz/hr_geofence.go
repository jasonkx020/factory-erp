package biz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

type geoPoint struct {
	Lng float64 `json:"lng"`
	Lat float64 `json:"lat"`
}

type geoFenceRow struct {
	ID      int64
	Name    string
	Polygon []geoPoint
	Enabled bool
	Remark  string
}

func ensureAttendanceGeofenceSchema(db *sql.DB) {
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS hr_attendance_geofence (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  polygon_json TEXT NOT NULL DEFAULT '[]',
  enabled INTEGER NOT NULL DEFAULT 1,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW()
)`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_in_lat DOUBLE PRECISION`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_in_lng DOUBLE PRECISION`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_out_lat DOUBLE PRECISION`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_out_lng DOUBLE PRECISION`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS punch_accuracy_m DOUBLE PRECISION`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS geofence_id BIGINT`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS hr_shift_geofence (
  shift_id BIGINT NOT NULL,
  geofence_id BIGINT NOT NULL,
  PRIMARY KEY (shift_id, geofence_id)
)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_hr_shift_geofence_fence ON hr_shift_geofence(geofence_id)`)
}

func (s *Services) loadGeofenceShiftLinks(geofenceID int64) (ids []int64, names []string) {
	rows, err := s.DB.Query(`SELECT sh.id, sh.name FROM hr_shift_geofence sg
		INNER JOIN hr_shift sh ON sh.id=sg.shift_id
		WHERE sg.geofence_id=? ORDER BY sh.id`, geofenceID)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			ids = append(ids, id)
			names = append(names, name)
		}
	}
	return ids, names
}

func parseShiftIDs(body map[string]interface{}) []int64 {
	raw, ok := body["shift_ids"]
	if !ok || raw == nil {
		return nil
	}
	out := []int64{}
	if arr, ok := raw.([]interface{}); ok {
		for _, v := range arr {
			if id, ok := asInt64(v); ok && id > 0 {
				out = append(out, id)
			}
		}
	}
	return out
}

func (s *Services) replaceGeofenceShifts(geofenceID int64, shiftIDs []int64) {
	_, _ = s.DB.Exec(`DELETE FROM hr_shift_geofence WHERE geofence_id=?`, geofenceID)
	for _, sid := range shiftIDs {
		_, _ = s.DB.Exec(`INSERT INTO hr_shift_geofence(shift_id, geofence_id) VALUES(?,?)
			ON CONFLICT DO NOTHING`, sid, geofenceID)
	}
}

func parsePolygonJSON(raw string) ([]geoPoint, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil, fmt.Errorf("empty polygon")
	}
	// Accept [[lng,lat],...] or [{"lng":..,"lat":..},...]
	var asPairs [][]float64
	if err := json.Unmarshal([]byte(raw), &asPairs); err == nil && len(asPairs) > 0 {
		out := make([]geoPoint, 0, len(asPairs))
		for _, p := range asPairs {
			if len(p) < 2 {
				continue
			}
			out = append(out, geoPoint{Lng: p[0], Lat: p[1]})
		}
		return normalizePolygonRing(out), nil
	}
	var asObjs []geoPoint
	if err := json.Unmarshal([]byte(raw), &asObjs); err != nil {
		return nil, err
	}
	return normalizePolygonRing(asObjs), nil
}

func normalizePolygonRing(pts []geoPoint) []geoPoint {
	if len(pts) < 3 {
		return pts
	}
	first, last := pts[0], pts[len(pts)-1]
	if first.Lng != last.Lng || first.Lat != last.Lat {
		pts = append(pts, first)
	}
	return pts
}

func polygonToJSON(pts []geoPoint) string {
	pairs := make([][]float64, 0, len(pts))
	for _, p := range pts {
		pairs = append(pairs, []float64{p.Lng, p.Lat})
	}
	b, _ := json.Marshal(pairs)
	return string(b)
}

// pointInPolygon: ray casting; pts is a closed or open ring of [lng,lat].
func pointInPolygon(lng, lat float64, pts []geoPoint) bool {
	if len(pts) < 3 {
		return false
	}
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		xi, yi := pts[i].Lng, pts[i].Lat
		xj, yj := pts[j].Lng, pts[j].Lat
		intersect := ((yi > lat) != (yj > lat)) &&
			(lng < (xj-xi)*(lat-yi)/(yj-yi+1e-18)+xi)
		if intersect {
			inside = !inside
		}
		j = i
	}
	return inside
}

func (s *Services) loadEnabledGeofences() ([]geoFenceRow, error) {
	return s.loadEnabledGeofencesForShift(0)
}

// loadEnabledGeofencesForShift：shiftID>0 时仅取该班次关联的启用围栏；否则全部启用围栏。
func (s *Services) loadEnabledGeofencesForShift(shiftID int64) ([]geoFenceRow, error) {
	ensureAttendanceGeofenceSchema(s.DB)
	var rows *sql.Rows
	var err error
	if shiftID > 0 {
		rows, err = s.DB.Query(`SELECT g.id, g.name, g.polygon_json, COALESCE(g.enabled,1), COALESCE(g.remark,'')
			FROM hr_attendance_geofence g
			INNER JOIN hr_shift_geofence sg ON sg.geofence_id=g.id
			WHERE sg.shift_id=? AND COALESCE(g.enabled,1)=1 ORDER BY g.id`, shiftID)
	} else {
		rows, err = s.DB.Query(`SELECT id, name, polygon_json, COALESCE(enabled,1), COALESCE(remark,'')
			FROM hr_attendance_geofence WHERE COALESCE(enabled,1)=1 ORDER BY id`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []geoFenceRow{}
	for rows.Next() {
		var id int64
		var name, pj, remark string
		var enabled int
		if err := rows.Scan(&id, &name, &pj, &enabled, &remark); err != nil {
			continue
		}
		poly, err := parsePolygonJSON(pj)
		if err != nil || len(poly) < 4 { // closed ring => at least 4 points
			continue
		}
		out = append(out, geoFenceRow{ID: id, Name: name, Polygon: poly, Enabled: enabled == 1, Remark: remark})
	}
	return out, nil
}

func (s *Services) matchGeofence(lng, lat float64) (geoFenceRow, bool) {
	return s.matchGeofenceInShift(lng, lat, 0)
}

func (s *Services) matchGeofenceInShift(lng, lat float64, shiftID int64) (geoFenceRow, bool) {
	list, err := s.loadEnabledGeofencesForShift(shiftID)
	if err != nil || len(list) == 0 {
		// 班次未绑围栏时回退到全部启用围栏
		if shiftID > 0 {
			return s.matchGeofenceInShift(lng, lat, 0)
		}
		return geoFenceRow{}, false
	}
	for _, f := range list {
		if pointInPolygon(lng, lat, f.Polygon) {
			return f, true
		}
	}
	return geoFenceRow{}, false
}

func bodyFloat(body map[string]interface{}, key string) (float64, bool) {
	v, ok := body[key]
	if !ok || v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		return t, !math.IsNaN(t)
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case string:
		var f float64
		_, err := fmt.Sscanf(strings.TrimSpace(t), "%f", &f)
		return f, err == nil
	default:
		return 0, false
	}
}

func (s *Services) handleAttendanceGeofences(c *gin.Context, method, action string) bool {
	ensureAttendanceGeofenceSchema(s.DB)
	switch action {
	case "list":
		rows, err := s.DB.Query(`SELECT id, name, polygon_json, COALESCE(enabled,1), COALESCE(remark,''), created_at, COALESCE(updated_at,'')
			FROM hr_attendance_geofence ORDER BY id DESC`)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id int64
			var name, pj, remark, created, updated string
			var enabled int
			_ = rows.Scan(&id, &name, &pj, &enabled, &remark, &created, &updated)
			pts, _ := parsePolygonJSON(pj)
			n := len(pts)
			if n > 0 && pts[0].Lng == pts[n-1].Lng && pts[0].Lat == pts[n-1].Lat {
				n--
			}
			shiftIDs, shiftNames := s.loadGeofenceShiftLinks(id)
			if shiftIDs == nil {
				shiftIDs = []int64{}
			}
			if shiftNames == nil {
				shiftNames = []string{}
			}
			list = append(list, gin.H{
				"id": id, "name": name, "polygon_json": pj, "polygon": pts,
				"point_count": n, "enabled": enabled == 1, "remark": remark,
				"created_at": created, "updated_at": updated,
				"shift_ids": shiftIDs, "shift_names": shiftNames,
				"shift_count": len(shiftIDs),
				"shift_label": strings.Join(shiftNames, "、"),
			})
		}
		api.OK(c, gin.H{
			"list": list, "total": len(list),
			"require_geofence": s.punchRequireGeofence(),
		})
		return true
	case "create":
		body := bindBody(c)
		name := strings.TrimSpace(strOr(body["name"]))
		if name == "" {
			api.FailJSON(c, "NAME_REQUIRED")
			return true
		}
		pj := strings.TrimSpace(strOr(body["polygon_json"]))
		if pj == "" {
			if raw, ok := body["polygon"]; ok {
				b, _ := json.Marshal(raw)
				pj = string(b)
			}
		}
		pts, err := parsePolygonJSON(pj)
		if err != nil || len(pts) < 4 {
			api.FailJSON(c, "POLYGON_INVALID")
			return true
		}
		pj = polygonToJSON(pts)
		enabled := 1
		if v, ok := body["enabled"]; ok {
			switch t := v.(type) {
			case bool:
				if !t {
					enabled = 0
				}
			case float64:
				if t == 0 {
					enabled = 0
				}
			}
		}
		remark := strOr(body["remark"])
		now := time.Now().Format("2006-01-02 15:04:05")
		res, err := s.DB.Exec(`INSERT INTO hr_attendance_geofence(name, polygon_json, enabled, remark, created_at, updated_at)
			VALUES(?,?,?,?,?,?)`, name, pj, enabled, nullStr(remark), now, now)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		if _, has := body["shift_ids"]; has {
			s.replaceGeofenceShifts(id, parseShiftIDs(body))
		}
		api.OK(c, gin.H{"id": id, "name": name, "polygon_json": pj, "enabled": enabled == 1})
		return true
	case "get":
		id := paramID(c)
		var name, pj, remark, created, updated string
		var enabled int
		err := s.DB.QueryRow(`SELECT name, polygon_json, COALESCE(enabled,1), COALESCE(remark,''), created_at, COALESCE(updated_at,'')
			FROM hr_attendance_geofence WHERE id=?`, id).Scan(&name, &pj, &enabled, &remark, &created, &updated)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		pts, _ := parsePolygonJSON(pj)
		shiftIDs, shiftNames := s.loadGeofenceShiftLinks(id)
		if shiftIDs == nil {
			shiftIDs = []int64{}
		}
		if shiftNames == nil {
			shiftNames = []string{}
		}
		api.OK(c, gin.H{
			"id": id, "name": name, "polygon_json": pj, "polygon": pts,
			"enabled": enabled == 1, "remark": remark, "created_at": created, "updated_at": updated,
			"shift_ids": shiftIDs, "shift_names": shiftNames,
			"shift_count": len(shiftIDs),
			"shift_label": strings.Join(shiftNames, "、"),
		})
		return true
	case "update":
		id := paramID(c)
		body := bindBody(c)
		sets := []string{}
		args := []interface{}{}
		if v := strings.TrimSpace(strOr(body["name"])); v != "" {
			sets = append(sets, "name=?")
			args = append(args, v)
		}
		if _, hasPJ := body["polygon_json"]; hasPJ || body["polygon"] != nil {
			pj := strings.TrimSpace(strOr(body["polygon_json"]))
			if pj == "" {
				if p, ok := body["polygon"]; ok {
					b, _ := json.Marshal(p)
					pj = string(b)
				}
			}
			pts, err := parsePolygonJSON(pj)
			if err != nil || len(pts) < 4 {
				api.FailJSON(c, "POLYGON_INVALID")
				return true
			}
			sets = append(sets, "polygon_json=?")
			args = append(args, polygonToJSON(pts))
		}
		if _, ok := body["enabled"]; ok {
			en := 1
			switch t := body["enabled"].(type) {
			case bool:
				if !t {
					en = 0
				}
			case float64:
				if t == 0 {
					en = 0
				}
			}
			sets = append(sets, "enabled=?")
			args = append(args, en)
		}
		if _, ok := body["remark"]; ok {
			sets = append(sets, "remark=?")
			args = append(args, strOr(body["remark"]))
		}
		if _, has := body["shift_ids"]; has {
			s.replaceGeofenceShifts(id, parseShiftIDs(body))
		}
		if len(sets) == 0 {
			api.OK(c, gin.H{"id": id})
			return true
		}
		sets = append(sets, "updated_at=?")
		args = append(args, time.Now().Format("2006-01-02 15:04:05"), id)
		_, err := s.DB.Exec(`UPDATE hr_attendance_geofence SET `+strings.Join(sets, ", ")+` WHERE id=?`, args...)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		api.OK(c, gin.H{"id": id})
		return true
	case "delete":
		id := paramID(c)
		_, _ = s.DB.Exec(`DELETE FROM hr_attendance_geofence WHERE id=?`, id)
		api.OK(c, gin.H{"id": id})
		return true
	}
	return true
}
