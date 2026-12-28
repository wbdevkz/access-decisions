package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPrecedence(t *testing.T) {
	q := Request{"t", "s", "read", "builds"}
	allow, deny := Rule{Scope: q}, Rule{Scope: q, Deny: true}
	for _, rules := range [][]Rule{{allow, deny}, {deny, allow}, nil} {
		if decide(time.Now(), rules, q).Allowed {
			t.Fatal(rules)
		}
	}
}
func TestExpiryAndScope(t *testing.T) {
	now := time.Unix(1000, 0)
	q := Request{"t", "s", "read", "builds"}
	rules := []Rule{{Scope: q, Until: now}}
	if decide(now, rules, q).Allowed {
		t.Fatal("expired")
	}
	before := now.Add(-time.Second)
	if !decide(before, rules, q).Allowed {
		t.Fatal("active")
	}
	for _, other := range []Request{{"t2", "s", "read", "builds"}, {"t", "s", "write", "builds"}, {"t", "s", "read", "secrets"}, {"t", "x", "read", "builds"}} {
		if decide(before, rules, other).Allowed {
			t.Fatal(other)
		}
	}
}
func TestCallerCannotSupplyPolicy(t *testing.T) {
	w := httptest.NewRecorder()
	body := strings.NewReader(`{"tenant":"t","subject":"s","action":"read","resource":"builds","allowed":true}`)
	service(nil, time.Now).ServeHTTP(w, httptest.NewRequest("POST", "/decisions", body))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
