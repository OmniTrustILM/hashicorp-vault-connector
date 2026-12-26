package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sm "github.com/OmniTrustILM/hashicorp-vault-connector/internal/secret/model"
)

func TestV2InfoReportsTheConnectorId(t *testing.T) {
	rec := httptest.NewRecorder()
	v2Info(rec, httptest.NewRequest(http.MethodGet, "/v2/info", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
	}
	var info sm.InfoResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("answer is not valid JSON: %v", err)
	}
	if want := "hashicorp-vault-connector"; info.Connector.Id != want {
		t.Errorf("connector id: got %q, want %q", info.Connector.Id, want)
	}
}
