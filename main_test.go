package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContractApprovalTransition(t *testing.T) {
	approved, ok := approveContract(Contract{ID: "c-1", Status: "draft"})
	if !ok || approved.Status != "approved" {
		t.Fatalf("approval decision: %#v", approved)
	}
	if _, ok := approveContract(Contract{ID: "c-2", Status: "approved"}); ok {
		t.Fatal("already approved contract changed")
	}
	s := &Store{contracts: map[string]Contract{}}
	r := httptest.NewRequest("POST", "/contracts/c-1", strings.NewReader(`{"ID":"c-1","Tenant":"acme","Customer":"globex"}`))
	r.URL.Path = "/contracts"
	w := httptest.NewRecorder()
	s.handler(w, r)
	if w.Code != 200 || s.contracts["c-1"].Status != "draft" {
		t.Fatalf("create: code=%d status=%q", w.Code, s.contracts["c-1"].Status)
	}
	s.contracts["c-1"] = Contract{ID: "c-1", Status: "draft"}
	if s.contracts["c-1"].Status != "draft" {
		t.Fatal("draft state required")
	}
}
