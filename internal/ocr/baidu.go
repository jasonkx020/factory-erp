package ocr

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	baiduTokenURL   = "https://aip.baidubce.com/oauth/2.0/token"
	baiduIDCardURL  = "https://aip.baidubce.com/rest/2.0/ocr/v1/idcard"
	baiduLicenseURL = "https://aip.baidubce.com/rest/2.0/ocr/v1/business_license"
)

// BaiduProvider calls Baidu AI OCR (身份证 / 营业执照).
type BaiduProvider struct {
	apiKey    string
	secretKey string
	http      *http.Client

	mu    sync.Mutex
	token string
	expAt time.Time
}

func NewBaidu(apiKey, secretKey string) *BaiduProvider {
	return &BaiduProvider{
		apiKey:    strings.TrimSpace(apiKey),
		secretKey: strings.TrimSpace(secretKey),
		http:      &http.Client{Timeout: 25 * time.Second},
	}
}

func (b *BaiduProvider) Name() string { return "baidu" }

func (b *BaiduProvider) accessToken(ctx context.Context) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.token != "" && time.Now().Before(b.expAt.Add(-2*time.Minute)) {
		return b.token, nil
	}
	u, _ := url.Parse(baiduTokenURL)
	q := u.Query()
	q.Set("grant_type", "client_credentials")
	q.Set("client_id", b.apiKey)
	q.Set("client_secret", b.secretKey)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return "", err
	}
	res, err := b.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("baidu token: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("baidu token parse: %w", err)
	}
	if out.AccessToken == "" {
		msg := out.ErrorDesc
		if msg == "" {
			msg = out.Error
		}
		if msg == "" {
			msg = string(body)
		}
		return "", fmt.Errorf("baidu token failed: %s", msg)
	}
	exp := out.ExpiresIn
	if exp <= 0 {
		exp = 2592000
	}
	b.token = out.AccessToken
	b.expAt = time.Now().Add(time.Duration(exp) * time.Second)
	return b.token, nil
}

func (b *BaiduProvider) postForm(ctx context.Context, endpoint string, form url.Values) (map[string]interface{}, error) {
	tok, err := b.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	endpoint = endpoint + "?access_token=" + url.QueryEscape(tok)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := b.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("baidu ocr: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("baidu ocr parse: %w", err)
	}
	if errNo, ok := raw["error_code"]; ok && fmt.Sprint(errNo) != "0" && fmt.Sprint(errNo) != "" {
		msg := fmt.Sprint(raw["error_msg"])
		if msg == "" || msg == "<nil>" {
			msg = string(body)
		}
		return nil, fmt.Errorf("baidu ocr error %v: %s", errNo, msg)
	}
	return raw, nil
}

func wordsField(words map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		v, ok := words[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case map[string]interface{}:
			if w, ok := t["words"]; ok {
				return strings.TrimSpace(fmt.Sprint(w))
			}
		case string:
			return strings.TrimSpace(t)
		}
	}
	return ""
}

func (b *BaiduProvider) RecognizeIDCard(ctx context.Context, image []byte, side string) (*IDCardResult, error) {
	form := url.Values{}
	form.Set("image", base64.StdEncoding.EncodeToString(image))
	form.Set("id_card_side", side)
	raw, err := b.postForm(ctx, baiduIDCardURL, form)
	if err != nil {
		return nil, err
	}
	words, _ := raw["words_result"].(map[string]interface{})
	res := &IDCardResult{
		Provider: "baidu",
		Side:     side,
		Name:     wordsField(words, "姓名"),
		IDCardNo: wordsField(words, "公民身份号码"),
		Address:  wordsField(words, "住址"),
	}
	if st, ok := raw["image_status"].(string); ok && st != "" && st != "normal" {
		res.RawHint = "image_status:" + st
	}
	return res, nil
}

func (b *BaiduProvider) RecognizeBusinessLicense(ctx context.Context, image []byte) (*BusinessLicenseResult, error) {
	form := url.Values{}
	form.Set("image", base64.StdEncoding.EncodeToString(image))
	raw, err := b.postForm(ctx, baiduLicenseURL, form)
	if err != nil {
		return nil, err
	}
	words, _ := raw["words_result"].(map[string]interface{})
	uscc := wordsField(words, "社会信用代码", "统一社会信用代码")
	lic := wordsField(words, "证件编号", "注册号")
	if uscc == "" {
		uscc = lic
	}
	if lic == "" {
		lic = uscc
	}
	return &BusinessLicenseResult{
		Provider:    "baidu",
		Name:        wordsField(words, "单位名称", "名称"),
		USCC:        uscc,
		LicenseNo:   lic,
		LegalPerson: wordsField(words, "法人", "法定代表人"),
		Address:     wordsField(words, "地址", "经营场所", "住所"),
	}, nil
}
