// Access decisions for trusted callers on the same host.
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

type Request struct {
	Tenant   string `json:"tenant"`
	Subject  string `json:"subject"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
}
type Rule struct {
	Scope Request
	Deny  bool
	Until time.Time
}
type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func decide(now time.Time, rules []Rule, q Request) Decision {
	allowed := false
	for _, r := range rules {
		if r.Scope != q || (!r.Until.IsZero() && !now.Before(r.Until)) {
			continue
		}
		if r.Deny {
			return Decision{false, "explicit deny"}
		}
		allowed = true
	}
	if allowed {
		return Decision{true, "matching grant"}
	}
	return Decision{false, "no active grant"}
}

func service(rules []Rule, clock func() time.Time) http.Handler {
	snapshot := append([]Rule(nil), rules...)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /decisions", func(w http.ResponseWriter, r *http.Request) {
		var q Request
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&q) != nil || decoder.Decode(new(any)) != io.EOF || q.Tenant == "" || q.Subject == "" || q.Resource == "" || q.Action == "" {
			http.Error(w, "invalid request", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(decide(clock(), snapshot, q))
	})
	return mux
}
func main() {
	rules := []Rule{{Scope: Request{"demo", "reviewer", "read", "builds"}}}
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", service(rules, time.Now)))
}
