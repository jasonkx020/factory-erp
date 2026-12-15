package biz

import (
	"errors"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/ocr"
)

// handleIdCardOCR is pluggable. When OCR is disabled/misconfigured → OCR_NOT_CONFIGURED (手填).
func (s *Services) handleIdCardOCR(c *gin.Context) bool {
	return s.respondIDCardOCR(c)
}

func (s *Services) respondIDCardOCR(c *gin.Context) bool {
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
	side := ocr.SideFromRequest(c)
	res, err := s.OCR.RecognizeIDCard(c.Request.Context(), img, side)
	if err != nil {
		s.failOCR(c, err)
		return true
	}
	api.OK(c, res)
	return true
}

func (s *Services) respondBusinessLicenseOCR(c *gin.Context) bool {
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
	res, err := s.OCR.RecognizeBusinessLicense(c.Request.Context(), img)
	if err != nil {
		s.failOCR(c, err)
		return true
	}
	api.OK(c, res)
	return true
}

func (s *Services) failOCR(c *gin.Context, err error) {
	if errors.Is(err, ocr.ErrNotConfigured) {
		api.FailJSON(c, "OCR_NOT_CONFIGURED")
		return
	}
	if errors.Is(err, ocr.ErrInvalidImage) {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	api.FailJSON(c, "OCR_FAILED:"+err.Error())
}
