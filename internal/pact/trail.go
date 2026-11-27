package pact

import (
	"encoding/json"
	"os"
)

// Step kinds of the PACT wire format.
const (
	KindOffer   = "offer"
	KindConsent = "consent"
	KindCommit  = "commit"
	KindReceipt = "receipt"
)

// ownDigestKey maps a step kind to the field that carries that step's digest.
var ownDigestKey = map[string]string{
	KindOffer:   "offer_digest",
	KindConsent: "consent_digest",
	KindCommit:  "commit_digest",
	KindReceipt: "receipt_digest",
}

// Trail is a sequence of chained PACT steps.
type Trail struct {
	Version string           `json:"version"`
	Steps   []map[string]any `json:"steps"`
}

// LoadTrail reads a trail from a file.
func LoadTrail(path string) (*Trail, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseTrail(raw)
}

// ParseTrail decodes a trail from JSON bytes.
func ParseTrail(raw []byte) (*Trail, error) {
	var trail Trail
	if err := json.Unmarshal(raw, &trail); err != nil {
		return nil, err
	}
	return &trail, nil
}

// StepKind returns the kind of a step, or an empty string.
func StepKind(step map[string]any) string {
	return String(step["kind"])
}

// StepBody returns the step without its own digest field and without
// prev_digest. Binding fields such as offer_digest inside a consent are
// content, and stay in the body.
func StepBody(step map[string]any) map[string]any {
	body := make(map[string]any, len(step))
	own := ownDigestKey[StepKind(step)]
	for k, v := range step {
		if k == "prev_digest" || k == own {
			continue
		}
		body[k] = v
	}
	return body
}

// StepDigest returns the digest of a step.
func StepDigest(step map[string]any) string {
	return Digest(StepBody(step))
}

// ConsentBody returns the signed part of a consent: the body without its
// digest, without prev_digest and without the signature itself.
func ConsentBody(consent map[string]any) map[string]any {
	body := StepBody(consent)
	delete(body, "signature")
	return body
}

// String returns a string field, or an empty string.
func String(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// Number returns a numeric field and whether it was numeric.
func Number(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	}
	return 0, false
}

// OfferTotal sums quantity times unit price over the items of an offer.
func OfferTotal(offer map[string]any) float64 {
	total := 0.0
	items, _ := offer["items"].([]any)
	for _, item := range items {
		fields, _ := item.(map[string]any)
		qty, _ := Number(fields["qty"])
		price, _ := Number(fields["unit_price"])
		total += qty * price
	}
	return total
}
