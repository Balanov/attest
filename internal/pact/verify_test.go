package pact

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func offer(merchant string, currency string, price float64) map[string]any {
	return map[string]any{
		"kind":            "offer",
		"merchant":        merchant,
		"currency":        currency,
		"items":           []any{map[string]any{"sku": "KB-87", "qty": float64(2), "unit_price": price, "name": nil}},
		"expires_at":      nil,
		"idempotency_key": nil,
		"created_at":      "2026-01-01T00:00:00Z",
	}
}

func chain(steps ...map[string]any) []map[string]any {
	prev := ""
	for _, step := range steps {
		if prev == "" {
			step["prev_digest"] = nil
		} else {
			step["prev_digest"] = prev
		}
		digest := StepDigest(step)
		switch StepKind(step) {
		case KindOffer:
			step["offer_digest"] = digest
		case KindConsent:
			step["consent_digest"] = digest
		case KindCommit:
			step["commit_digest"] = digest
		case KindReceipt:
			step["receipt_digest"] = digest
		}
		prev = digest
	}
	return steps
}

func validTrail() *Trail {
	o := offer("https://shop.example", "EUR", 129)
	o["offer_digest"] = Digest(o)
	consent := map[string]any{
		"kind":         KindConsent,
		"offer_digest": o["offer_digest"],
		"approver":     "user:local",
		"decided_at":   "2026-01-01T00:00:04Z",
		"scope":        "commit",
	}
	commit := map[string]any{
		"kind":            KindCommit,
		"offer_digest":    o["offer_digest"],
		"consent_digest":  "",
		"idempotency_key": "idem-0001",
		"at":              "2026-01-01T00:00:05Z",
	}
	consent["consent_digest"] = Digest(consent)
	commit["consent_digest"] = consent["consent_digest"]
	receipt := map[string]any{
		"kind":              KindReceipt,
		"commit_digest":     "",
		"merchant":          "https://shop.example",
		"reference":         "PSP-REF-0001",
		"settled_amount":    float64(258),
		"currency":          "EUR",
		"at":                "2026-01-01T00:00:09Z",
		"provider_assertion": nil,
	}
	commit["commit_digest"] = Digest(commit)
	receipt["commit_digest"] = commit["commit_digest"]
	return &Trail{Version: "0.1.0", Steps: chain(o, consent, commit, receipt)}
}

func TestVerifyAcceptsAValidTrail(t *testing.T) {
	verdict := Verify(validTrail(), Policy{}, time.Now())
	if !verdict.OK {
		t.Fatalf("expected a valid trail, got %+v", verdict.Problems)
	}
	if verdict.Steps != 4 {
		t.Fatalf("expected 4 steps, got %d", verdict.Steps)
	}
}

func TestVerifyRejectsATamperedAmount(t *testing.T) {
	trail := validTrail()
	trail.Steps[3]["settled_amount"] = float64(1)
	verdict := Verify(trail, Policy{}, time.Now())
	if verdict.OK {
		t.Fatal("expected a tampered trail to be rejected")
	}
	found := false
	for _, problem := range verdict.Problems {
		if problem.Code == "amount_mismatch" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected amount_mismatch, got %+v", verdict.Problems)
	}
}

func TestVerifyRejectsAMissingConsent(t *testing.T) {
	trail := validTrail()
	trail.Steps = trail.Steps[:1]
	trail.Steps = append(trail.Steps, trail.Steps[0])
	verdict := Verify(trail, Policy{}, time.Now())
	if verdict.OK {
		t.Fatal("expected a trail without consent to be rejected")
	}
}

func TestVerifyEnforcesPolicyLimits(t *testing.T) {
	limit := float64(1)
	verdict := Verify(validTrail(), Policy{MaxAmount: &limit}, time.Now())
	if verdict.OK {
		t.Fatal("expected the policy limit to reject the trail")
	}
}

func TestVerifyRejectsAnExpiredOffer(t *testing.T) {
	trail := validTrail()
	trail.Steps[0]["expires_at"] = "2020-01-01T00:00:00Z"
	verdict := Verify(trail, Policy{}, time.Now())
	if verdict.OK {
		t.Fatal("expected an expired offer to be rejected")
	}
}

func TestReferenceVectorsFromThePactRepository(t *testing.T) {
	dir := filepath.Join("..", "..", "vectors")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("no vectors directory: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var vector struct {
			Name   string      `json:"name"`
			Expect string      `json:"expect"`
			Policy Policy      `json:"policy"`
			Trail  *Trail      `json:"trail"`
		}
		if err := json.Unmarshal(raw, &vector); err != nil {
			t.Fatal(err)
		}
		verdict := Verify(vector.Trail, vector.Policy, time.Now())
		wantValid := vector.Expect == "valid"
		if verdict.OK != wantValid {
			t.Fatalf("vector %s: expected %s, got %+v", vector.Name, vector.Expect, verdict.Problems)
		}
		checked++
	}
	if checked == 0 {
		t.Skip("no vectors found")
	}
}
