package ocr

import (
	"context"
	"testing"
)

func TestNewDisabled(t *testing.T) {
	s := New(Config{Enabled: false, Provider: "mock"})
	if s.Ready() {
		t.Fatal("disabled should not be ready")
	}
	_, err := s.RecognizeIDCard(context.Background(), []byte("x"), "front")
	if err != ErrNotConfigured {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}

func TestMockIDCardAndLicense(t *testing.T) {
	s := New(Config{Enabled: true, Provider: "mock"})
	if !s.Ready() || s.ProviderName() != "mock" {
		t.Fatalf("mock not ready")
	}
	id, err := s.RecognizeIDCard(context.Background(), []byte("photo"), "front")
	if err != nil {
		t.Fatal(err)
	}
	if id.Name == "" || id.IDCardNo == "" {
		t.Fatalf("empty idcard: %+v", id)
	}
	lic, err := s.RecognizeBusinessLicense(context.Background(), []byte("photo"))
	if err != nil {
		t.Fatal(err)
	}
	if lic.Name == "" || lic.USCC == "" {
		t.Fatalf("empty license: %+v", lic)
	}
}

func TestBaiduWithoutKeysNotReady(t *testing.T) {
	s := New(Config{Enabled: true, Provider: "baidu"})
	if s.Ready() {
		t.Fatal("baidu without keys must not be ready")
	}
}

func TestNormalizeSide(t *testing.T) {
	if normalizeSide("BACK") != SideBack {
		t.Fatal("back")
	}
	if normalizeSide("") != SideFront {
		t.Fatal("front default")
	}
}

func TestWordsFieldParse(t *testing.T) {
	words := map[string]interface{}{
		"姓名": map[string]interface{}{"words": "张三"},
		"公民身份号码": map[string]interface{}{"words": "110101199001011234"},
	}
	if wordsField(words, "姓名") != "张三" {
		t.Fatal("name")
	}
	if wordsField(words, "公民身份号码") != "110101199001011234" {
		t.Fatal("id")
	}
}
