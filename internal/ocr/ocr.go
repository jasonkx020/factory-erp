// Package ocr provides pluggable ID-card / business-license / scale-display recognition.
// When disabled or misconfigured, callers should return OCR_NOT_CONFIGURED
// so clients can fall back to manual entry.
// Scale OCR must not invent weights: unrecognized images return an empty draft.
package ocr

import (
	"context"
	"fmt"
	"strings"
)

const (
	KindIDCard          = "id-card"
	KindBusinessLicense = "business-license"
	KindScale           = "scale"

	SideFront = "front"
	SideBack  = "back"
)

// IDCardResult matches App / HR consumers (name, id_card_no, address).
type IDCardResult struct {
	Name     string `json:"name"`
	IDCardNo string `json:"id_card_no"`
	Address  string `json:"address"`
	Side     string `json:"side,omitempty"`
	Provider string `json:"provider,omitempty"`
	RawHint  string `json:"message,omitempty"`
}

// BusinessLicenseResult matches supplier onboard (name, uscc, legal_person).
type BusinessLicenseResult struct {
	Name        string `json:"name"`
	USCC        string `json:"uscc"`
	LicenseNo   string `json:"license_no"`
	LegalPerson string `json:"legal_person"`
	Address     string `json:"address,omitempty"`
	Provider    string `json:"provider,omitempty"`
	RawHint     string `json:"message,omitempty"`
}

// ScaleResult is a draft reading of a weighbridge display. Weight stays 0 until a provider actually reads it.
type ScaleResult struct {
	Weight     float64 `json:"weight"`
	Unit       string  `json:"unit,omitempty"`
	RawText    string  `json:"raw_text,omitempty"`
	Recognized bool    `json:"recognized"`
	Provider   string  `json:"provider,omitempty"`
	RawHint    string  `json:"message,omitempty"`
}

// Provider recognizes document images.
type Provider interface {
	Name() string
	RecognizeIDCard(ctx context.Context, image []byte, side string) (*IDCardResult, error)
	RecognizeBusinessLicense(ctx context.Context, image []byte) (*BusinessLicenseResult, error)
}

// ScaleProvider is optional. Providers without a real scale reader must not invent numbers.
type ScaleProvider interface {
	RecognizeScale(ctx context.Context, image []byte) (*ScaleResult, error)
}

// ErrNotConfigured means OCR is off or credentials missing — client should hand-fill.
var ErrNotConfigured = fmt.Errorf("OCR_NOT_CONFIGURED")

// ErrInvalidImage means multipart/image missing or empty.
var ErrInvalidImage = fmt.Errorf("INVALID_IMAGE")

// Config mirrors config.OCRConfig fields needed by providers.
type Config struct {
	Enabled        bool
	Provider       string
	BaiduAPIKey    string
	BaiduSecretKey string
}

// Service routes to a concrete provider.
type Service struct {
	cfg Config
	p   Provider
}

// New builds an OCR service. When Enabled=false or provider cannot start, Recognize* returns ErrNotConfigured.
func New(cfg Config) *Service {
	s := &Service{cfg: cfg}
	if !cfg.Enabled {
		return s
	}
	name := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch name {
	case "", "stub":
		// enabled but no provider → treat as not configured
		return s
	case "mock", "demo", "local":
		s.p = &MockProvider{}
	case "baidu":
		if strings.TrimSpace(cfg.BaiduAPIKey) == "" || strings.TrimSpace(cfg.BaiduSecretKey) == "" {
			return s
		}
		s.p = NewBaidu(cfg.BaiduAPIKey, cfg.BaiduSecretKey)
	default:
		return s
	}
	return s
}

// Ready is true when a provider is wired.
func (s *Service) Ready() bool {
	return s != nil && s.p != nil
}

// ProviderName returns active provider or empty.
func (s *Service) ProviderName() string {
	if s == nil || s.p == nil {
		return ""
	}
	return s.p.Name()
}

func normalizeSide(side string) string {
	side = strings.ToLower(strings.TrimSpace(side))
	if side == "back" || side == "reverse" || side == "national" {
		return SideBack
	}
	return SideFront
}

// RecognizeIDCard runs ID-card OCR.
func (s *Service) RecognizeIDCard(ctx context.Context, image []byte, side string) (*IDCardResult, error) {
	if s == nil || s.p == nil {
		return nil, ErrNotConfigured
	}
	if len(image) == 0 {
		return nil, ErrInvalidImage
	}
	side = normalizeSide(side)
	res, err := s.p.RecognizeIDCard(ctx, image, side)
	if err != nil {
		return nil, err
	}
	if res != nil {
		res.Side = side
		if res.Provider == "" {
			res.Provider = s.p.Name()
		}
	}
	return res, nil
}

// RecognizeScale runs weighbridge display OCR. Missing scale support returns ErrNotConfigured.
func (s *Service) RecognizeScale(ctx context.Context, image []byte) (*ScaleResult, error) {
	if s == nil || s.p == nil {
		return nil, ErrNotConfigured
	}
	sp, ok := s.p.(ScaleProvider)
	if !ok {
		return nil, ErrNotConfigured
	}
	if len(image) == 0 {
		return nil, ErrInvalidImage
	}
	res, err := sp.RecognizeScale(ctx, image)
	if err != nil {
		return nil, err
	}
	if res != nil && res.Provider == "" {
		res.Provider = s.p.Name()
	}
	return res, nil
}

// RecognizeBusinessLicense runs business-license OCR.
func (s *Service) RecognizeBusinessLicense(ctx context.Context, image []byte) (*BusinessLicenseResult, error) {
	if s == nil || s.p == nil {
		return nil, ErrNotConfigured
	}
	if len(image) == 0 {
		return nil, ErrInvalidImage
	}
	res, err := s.p.RecognizeBusinessLicense(ctx, image)
	if err != nil {
		return nil, err
	}
	if res != nil && res.Provider == "" {
		res.Provider = s.p.Name()
	}
	return res, nil
}
