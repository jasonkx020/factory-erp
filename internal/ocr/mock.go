package ocr

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// MockProvider returns deterministic fields for local/demo when cloud OCR is not wired.
// If the image bytes contain an 18-digit ID or 18-char USCC-like pattern as ASCII, those are preferred.
// Scale OCR only extracts a number already present in the image bytes and never invents a weight.
type MockProvider struct{}

func (m *MockProvider) Name() string { return "mock" }

var (
	reIDCard = regexp.MustCompile(`[1-9]\d{5}(?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]`)
	reUSCC   = regexp.MustCompile(`[0-9A-Z]{18}`)
	reScale  = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

func (m *MockProvider) RecognizeIDCard(_ context.Context, image []byte, side string) (*IDCardResult, error) {
	res := &IDCardResult{
		Provider: "mock",
		RawHint:  "mock OCR：演示数据，请核对后手改",
		Side:     side,
	}
	if side == SideBack {
		res.RawHint = "mock OCR：反面无姓名/证号字段，请手填或拍正面"
		return res, nil
	}
	res.Name = "演示姓名"
	res.IDCardNo = "110101199001011234"
	res.Address = "演示省演示市演示区演示路1号"
	if id := reIDCard.Find(image); len(id) == 18 {
		res.IDCardNo = string(id)
		res.RawHint = "mock OCR：从图片字节中提取到证号样例"
	}
	return res, nil
}

func (m *MockProvider) RecognizeBusinessLicense(_ context.Context, image []byte) (*BusinessLicenseResult, error) {
	res := &BusinessLicenseResult{
		Provider:    "mock",
		Name:        "演示贸易有限公司",
		USCC:        "91110000MA01234567",
		LicenseNo:   "91110000MA01234567",
		LegalPerson: "演示法人",
		Address:     "演示省演示市演示区演示路88号",
		RawHint:     "mock OCR：演示数据，请核对后手改",
	}
	if u := reUSCC.Find(image); len(u) == 18 {
		res.USCC = string(u)
		res.LicenseNo = string(u)
		res.RawHint = "mock OCR：从图片字节中提取到信用代码样例"
	}
	return res, nil
}

func (m *MockProvider) RecognizeScale(_ context.Context, image []byte) (*ScaleResult, error) {
	res := &ScaleResult{
		Provider:   "mock",
		Recognized: false,
		RawHint:    "未能识别磅显，请手填",
	}
	text := printableASCII(image)
	res.RawText = text
	if hit := reScale.FindString(text); hit != "" {
		if w, err := strconv.ParseFloat(hit, 64); err == nil && w > 0 {
			res.Weight = w
			res.Unit = "kg"
			res.Recognized = true
			res.RawHint = "mock OCR：仅提取图片中已有数字，请人工确认"
		}
	}
	return res, nil
}

func printableASCII(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if c <= unicode.MaxASCII && (unicode.IsPrint(rune(c)) || c == ' ' || c == '\n' || c == '\t') {
			sb.WriteByte(c)
		}
	}
	return strings.TrimSpace(sb.String())
}
