package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/FachengG/ai18n/examples/vue/backend/vending"
)

func doJSON(t *testing.T, router http.Handler, method, path, locale, token string, body any) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if locale != "" {
		req.Header.Set("Accept-Language", locale)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("%s %s: decode %q: %v", method, path, rec.Body.String(), err)
	}
	return rec, payload
}

func TestVendingAPI(t *testing.T) {
	router := NewRouter(vending.NewStore())

	rec, payload := doJSON(t, router, http.MethodGet, "/api/health", "zh-CN", "", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Language") != "zh-CN" || payload["message"] != "服务运行中。" {
		t.Fatalf("health = %d %v", rec.Code, payload)
	}

	rec, payload = doJSON(t, router, http.MethodPost, "/api/login", "ja-JP", "", map[string]any{"username": "", "password": ""})
	if rec.Code != http.StatusBadRequest || payload["error"] != "ユーザー名は必須です。" {
		t.Fatalf("empty login = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/login", "en-US", "", map[string]any{"username": "demo", "password": "wrong"})
	if rec.Code != http.StatusUnauthorized || payload["error"] != "Invalid username or password." {
		t.Fatalf("bad login = %d %v", rec.Code, payload)
	}

	rec, payload = doJSON(t, router, http.MethodPost, "/api/login", "es-ES", "", map[string]any{"username": "demo", "password": "vending123"})
	if rec.Code != http.StatusOK || payload["message"] != "¡Bienvenido, demo!" {
		t.Fatalf("login = %d %v", rec.Code, payload)
	}
	token, _ := payload["token"].(string)
	if token == "" {
		t.Fatal("login returned empty token")
	}

	rec, payload = doJSON(t, router, http.MethodGet, "/api/machine", "zh-CN", token, nil)
	products, _ := payload["products"].([]any)
	if rec.Code != http.StatusOK || len(products) != 5 {
		t.Fatalf("machine = %d %v", rec.Code, payload)
	}
	first, _ := products[0].(map[string]any)
	if first["name"] != "可乐" {
		t.Fatalf("product name = %v", first["name"])
	}
	logs, _ := payload["logs"].([]any)
	if len(logs) != 1 || logs[0].(map[string]any)["message"] != "已登录为 demo。" {
		t.Fatalf("logs = %v", logs)
	}

	rec, payload = doJSON(t, router, http.MethodPost, "/api/coins", "en-US", token, map[string]any{"amount_cents": 10})
	if rec.Code != http.StatusBadRequest || payload["error"] != "Unsupported coin amount." {
		t.Fatalf("unsupported coin = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/coins", "en-US", token, map[string]any{"amount_cents": 100})
	if rec.Code != http.StatusOK || payload["message"] != "Inserted $1.00." || payload["balance_cents"].(float64) != 100 {
		t.Fatalf("coin = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/purchase", "en-US", token, map[string]any{"product_id": "a1"})
	if rec.Code != http.StatusBadRequest || payload["error"] != "Insufficient balance. Insert more coins." {
		t.Fatalf("insufficient = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/purchase", "zh-CN", token, map[string]any{"product_id": "b1"})
	if rec.Code != http.StatusConflict || payload["error"] != "糖果 已售罄。" {
		t.Fatalf("out of stock = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/purchase", "en-US", token, map[string]any{"product_id": "zz"})
	if rec.Code != http.StatusNotFound || payload["error"] != "Product not found." {
		t.Fatalf("not found = %d %v", rec.Code, payload)
	}

	rec, _ = doJSON(t, router, http.MethodPost, "/api/coins", "en-US", token, map[string]any{"amount_cents": 100})
	if rec.Code != http.StatusOK {
		t.Fatalf("second coin = %d", rec.Code)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/purchase", "en-US", token, map[string]any{"product_id": "a1"})
	if rec.Code != http.StatusOK || payload["message"] != "Dispensed Cola." || payload["balance_cents"].(float64) != 50 {
		t.Fatalf("purchase = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/restock", "en-US", token, nil)
	if rec.Code != http.StatusOK || payload["message"] != "Machine restocked." {
		t.Fatalf("restock = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/refund", "en-US", token, nil)
	if rec.Code != http.StatusOK || payload["message"] != "Returned $0.50." || payload["balance_cents"].(float64) != 0 {
		t.Fatalf("refund = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/refund", "en-US", token, nil)
	if rec.Code != http.StatusBadRequest || payload["error"] != "No credit to refund." {
		t.Fatalf("second refund = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodPost, "/api/logout", "en-US", token, nil)
	if rec.Code != http.StatusOK || payload["message"] != "Signed out." {
		t.Fatalf("logout = %d %v", rec.Code, payload)
	}
	rec, payload = doJSON(t, router, http.MethodGet, "/api/machine", "en-US", token, nil)
	if rec.Code != http.StatusUnauthorized || payload["error"] != "You must sign in first." {
		t.Fatalf("after logout = %d %v", rec.Code, payload)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !bytes.Contains(rec.Body.Bytes(), []byte("Invalid request.")) {
		t.Fatalf("bad JSON = %d %s", rec.Code, rec.Body.String())
	}

	rec, payload = doJSON(t, router, http.MethodGet, "/api/i18n", "en-US", "", nil)
	locales, _ := payload["locales"].(map[string]any)
	if rec.Code != http.StatusOK || len(locales) != 4 {
		t.Fatalf("i18n = %d %v", rec.Code, payload)
	}
}
