package pact

import (
	"fmt"
	"math"
	"time"
)

// Problem is one rejection reason.
type Problem struct {
	Code   string `json:"code"`
	Detail string `json:"detail,omitempty"`
}

// Verdict is the result of verifying a trail.
type Verdict struct {
	OK       bool      `json:"ok"`
	Problems []Problem `json:"problems"`
	Steps    int       `json:"steps"`
}

// Policy states what a verifier is allowed to allow. It is supplied by the
// verifier, never by the trail.
type Policy struct {
	MaxAmount          *float64 `json:"max_amount"`
	Currency           string   `json:"currency"`
	RequireConsent     *bool    `json:"require_consent"`
	RequireIdempotency *bool    `json:"require_idempotency"`
	AllowedMerchants   []string `json:"allowed_merchants"`
	ConsentSecret      string   `json:"consent_secret"`
	RequiredSteps      []string `json:"required_steps"`
}

// Verify checks a trail against the PACT rules and a policy. It fails closed:
// any violation rejects the whole trail.
func Verify(trail *Trail, policy Policy, now time.Time) Verdict {
	problems := []Problem{}
	add := func(code, detail string) {
		problems = append(problems, Problem{Code: code, Detail: detail})
	}
	if trail == nil || len(trail.Steps) == 0 {
		add("empty_trail", "")
		return Verdict{OK: false, Problems: problems, Steps: 0}
	}
	prev := ""
	byKind := map[string]map[string]any{}
	idempotency := map[string]bool{}
	needIdempotency := policy.RequireIdempotency == nil || *policy.RequireIdempotency
	for i, step := range trail.Steps {
		kind := StepKind(step)
		computed := StepDigest(step)
		own := ownDigestKey[kind]
		if own == "" {
			add("unknown_step_kind", fmt.Sprintf("step %d", i))
		} else if String(step[own]) != computed {
			add("digest_mismatch", fmt.Sprintf("step %d (%s)", i, kind))
		}
		link, hasLink := step["prev_digest"]
		linkText := ""
		if hasLink && link != nil {
			linkText = String(link)
		}
		if linkText != prev {
			add("chain_break", fmt.Sprintf("step %d (%s)", i, kind))
		}
		prev = computed
		if kind != "" {
			byKind[kind] = step
		}
		if kind == KindCommit && needIdempotency {
			key := String(step["idempotency_key"])
			if key == "" {
				add("missing_idempotency_key", fmt.Sprintf("step %d", i))
			} else if idempotency[key] {
				add("idempotency_reuse", fmt.Sprintf("step %d", i))
			} else {
				idempotency[key] = true
			}
		}
		if kind == KindOffer {
			if expires := String(step["expires_at"]); expires != "" {
				if parsed, err := time.Parse(time.RFC3339, expires); err == nil && parsed.Before(now) {
					add("offer_expired", fmt.Sprintf("step %d", i))
				}
			}
		}
	}
	offer := byKind[KindOffer]
	consent := byKind[KindConsent]
	commit := byKind[KindCommit]
	receipt := byKind[KindReceipt]
	if commit != nil {
		if consent == nil {
			add("missing_consent", "")
		} else if String(consent["offer_digest"]) != String(commit["offer_digest"]) {
			add("consent_not_bound_to_offer", "")
		}
		if policy.RequireConsent != nil && *policy.RequireConsent && consent == nil {
			add("consent_required", "")
		}
	}
	if receipt != nil {
		if commit == nil {
			add("receipt_without_commit", "")
		} else if String(receipt["commit_digest"]) != String(commit["commit_digest"]) {
			add("receipt_not_bound_to_commit", "")
		}
		if offer != nil {
			total := OfferTotal(offer)
			settled, _ := Number(receipt["settled_amount"])
			if math.Abs(total-settled) > 0.005 {
				add("amount_mismatch", fmt.Sprintf("%g offered vs %g settled", total, settled))
			}
			if String(offer["currency"]) != String(receipt["currency"]) {
				add("currency_mismatch", String(offer["currency"])+" vs "+String(receipt["currency"]))
			}
		}
	}
	if consent != nil && policy.ConsentSecret != "" {
		if !VerifySignature(ConsentBody(consent), String(consent["signature"]), policy.ConsentSecret) {
			add("consent_signature_invalid", "")
		}
	}
	if offer != nil {
		if policy.MaxAmount != nil && OfferTotal(offer) > *policy.MaxAmount {
			add("policy_max_amount", fmt.Sprintf("limit %g", *policy.MaxAmount))
		}
		if policy.Currency != "" && String(offer["currency"]) != policy.Currency {
			add("policy_currency", String(offer["currency"]))
		}
		if len(policy.AllowedMerchants) > 0 {
			allowed := false
			for _, merchant := range policy.AllowedMerchants {
				if merchant == String(offer["merchant"]) {
					allowed = true
				}
			}
			if !allowed {
				add("policy_merchant_not_allowed", String(offer["merchant"]))
			}
		}
	}
	for _, kind := range policy.RequiredSteps {
		if byKind[kind] == nil {
			add("policy_missing_step", kind)
		}
	}
	return Verdict{OK: len(problems) == 0, Problems: problems, Steps: len(trail.Steps)}
}
