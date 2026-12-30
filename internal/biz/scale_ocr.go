package biz

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/ocr"
)

func (s *Services) respondScaleOCR(c *gin.Context) bool {
	if s.OCR == nil || !s.OCR.Ready() {
		api.FailJSON(c, "OCR_NOT_CONFIGURED")
		return true
	}
	img, _, err := ocr.ReadUploadImage(c)
	if err != nil {
		if errors.Is(err, ocr.ErrInvalidImage) {
			api.FailJSON(c, "INVALID_REQUEST")
			return true
		}
		api.FailJSON(c, "UPLOAD_READ_FAILED")
		return true
	}
	res, err := s.OCR.RecognizeScale(c.Request.Context(), img)
	if err != nil {
		s.failOCR(c, err)
		return true
	}
	ticketID, _ := asInt64(c.PostForm("weigh_ticket_id"))
	if ticketID <= 0 {
		ticketID, _ = asInt64(c.Query("weigh_ticket_id"))
	}
	imageURL := strOr(c.PostForm("image_url"))
	draft := gin.H{
		"kind": "scale", "recognized": res != nil && res.Recognized, "weight": 0.0,
		"unit": "", "raw_text": "", "provider": "", "message": "未能识别磅显，请手填",
		"confirmed": false,
	}
	if res != nil {
		draft["weight"] = res.Weight
		draft["unit"] = res.Unit
		draft["raw_text"] = res.RawText
		draft["provider"] = res.Provider
		if res.RawHint != "" {
			draft["message"] = res.RawHint
		}
		if !res.Recognized {
			draft["weight"] = 0
		}
	}
	if ticketID > 0 {
		if imageURL != "" {
			_, _ = s.addEvidence(c, "weigh_ticket", ticketID, "scale_photo", imageURL, gin.H{"slot": "scale"})
		}
		raw, _ := json.Marshal(draft)
		_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET ocr_draft_json=?, updated_at=NOW() WHERE id=? AND COALESCE(status,'') NOT IN ('void')`, string(raw), ticketID)
		s.writeAuditCtx(c, "weigh_ticket", ticketID, "ocr_scale_draft", "scale_ocr", nil, draft)
	}
	api.OK(c, draft)
	return true
}

func (s *Services) confirmScaleOCRDraft(c *gin.Context) bool {
	id := paramID(c)
	body := bindBody(c)
	var status, draftJSON string
	err := s.DB.QueryRow(`SELECT COALESCE(status,''), COALESCE(ocr_draft_json,'') FROM pur_weigh_ticket WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
		Scan(&status, &draftJSON)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status == "void" {
		api.FailJSON(c, "VOIDED")
		return true
	}
	draft := map[string]interface{}{}
	if draftJSON != "" {
		_ = json.Unmarshal([]byte(draftJSON), &draft)
	}
	if w, ok := asFloat(body["gross_weight"]); ok && w > 0 {
		draft["confirmed_gross_weight"] = w
	} else if w, ok := asFloat(body["weight"]); ok && w > 0 {
		draft["confirmed_gross_weight"] = w
	} else {
		api.FailJSON(c, "GROSS_WEIGHT_REQUIRED")
		return true
	}
	draft["confirmed"] = true
	draft["kind"] = "scale"
	raw, _ := json.Marshal(draft)
	before := s.loadWeighTicket(id)
	if _, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET ocr_draft_json=?, updated_at=NOW() WHERE id=?`, string(raw), id); err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	s.writeAuditCtx(c, "weigh_ticket", id, "ocr_scale_confirm", "manual_confirm", before, s.loadWeighTicket(id))
	api.OK(c, s.loadWeighTicket(id))
	return true
}
