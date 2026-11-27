package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGet(t *testing.T) {
	r := newRouter(NewStore())
	rec := do(t, r, "POST", "/products", `{"name":"Клавиатура","sku":"KB-100","price":199.5,"tags":["a"]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, r, "GET", "/products/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("get: %d", rec.Code)
	}
	if rec := do(t, r, "GET", "/products/99", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if rec := do(t, r, "GET", "/products/abc", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestValidation(t *testing.T) {
	r := newRouter(NewStore())
	bad := []string{
		`{"name":"x","sku":"KB-100","price":10}`,
		`{"name":"Клавиатура","sku":"KB-100","price":-5}`,
		`{"name":"Клавиатура","price":10}`,
		`not json`,
	}
	for _, body := range bad {
		if rec := do(t, r, "POST", "/products", body); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("body %q: expected 422, got %d", body, rec.Code)
		}
	}
}

func TestAnalyze(t *testing.T) {
	r := newRouter(NewStore())
	rec := do(t, r, "POST", "/analyze",
		`{"customer":"c1","lines":[{"name":"a","price":10,"qty":2},{"name":"b","price":5,"qty":1}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze: %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"total":25`) {
		t.Fatalf("unexpected body: %s", rec.Body)
	}
	if rec := do(t, r, "POST", "/analyze", `{"customer":"c1","lines":[]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty lines: %d", rec.Code)
	}
}

func TestOpenAPIServed(t *testing.T) {
	r := newRouter(NewStore())
	rec := do(t, r, "GET", "/openapi.yaml", "")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "openapi:") {
		t.Fatalf("openapi: %d", rec.Code)
	}
}
