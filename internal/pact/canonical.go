// Package pact implements the PACT wire format: canonical JSON, content digests
// and fail-closed verification of agent payment trails.
//
// The canonical encoding is part of the wire format. Two implementations that
// agree byte for byte here agree on every digest.
package pact

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Canonical renders a decoded JSON value in the PACT canonical form:
// object keys sorted lexicographically, no insignificant whitespace, UTF-8.
// Null members are preserved. Members absent from the source document are
// absent here too.
func Canonical(v any) string {
	var buf bytes.Buffer
	writeValue(&buf, v)
	return buf.String()
}

func writeValue(buf *bytes.Buffer, v any) {
	switch t := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if t {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		writeString(buf, t)
	case float64:
		writeNumber(buf, t)
	case json.Number:
		buf.WriteString(t.String())
	case []any:
		buf.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeValue(buf, item)
		}
		buf.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeString(buf, k)
			buf.WriteByte(':')
			writeValue(buf, t[k])
		}
		buf.WriteByte('}')
	default:
		encoded, err := json.Marshal(t)
		if err != nil {
			buf.WriteString("null")
			return
		}
		buf.Write(encoded)
	}
}

// writeString quotes a string the way JSON.stringify does, without escaping
// HTML characters.
func writeString(buf *bytes.Buffer, s string) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		buf.WriteString("\"\"")
		return
	}
	buf.WriteString(strings.TrimRight(b.String(), "\n"))
}

// writeNumber prints a number the way JSON.stringify does: integers without a
// fractional part, everything else in the shortest round-trip form.
func writeNumber(buf *bytes.Buffer, f float64) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		buf.WriteString("null")
		return
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e21 {
		buf.WriteString(strconv.FormatInt(int64(f), 10))
		return
	}
	buf.WriteString(normaliseExponent(strconv.FormatFloat(f, 'g', -1, 64)))
}

// normaliseExponent trims the leading zero of an exponent, so 1e-07 becomes
// 1e-7 and matches the JavaScript reference implementation.
func normaliseExponent(s string) string {
	index := strings.IndexAny(s, "eE")
	if index < 0 {
		return s
	}
	mantissa := s[:index]
	exponent := s[index+1:]
	sign := ""
	if strings.HasPrefix(exponent, "+") {
		sign = "+"
		exponent = exponent[1:]
	} else if strings.HasPrefix(exponent, "-") {
		sign = "-"
		exponent = exponent[1:]
	}
	exponent = strings.TrimLeft(exponent, "0")
	if exponent == "" {
		exponent = "0"
	}
	return mantissa + "e" + sign + exponent
}

// Digest returns the content address of a value: "sha256:" plus the hex
// SHA-256 of its canonical form.
func Digest(v any) string {
	sum := sha256.Sum256([]byte(Canonical(v)))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Sign returns the HMAC-SHA256 of a value's canonical form. It authenticates
// content, never a person.
func Sign(v any, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(Canonical(v)))
	return "hmac-sha256:" + hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature checks an HMAC signature in constant time.
func VerifySignature(v any, signature, secret string) bool {
	if signature == "" {
		return false
	}
	expected := Sign(v, secret)
	return hmac.Equal([]byte(expected), []byte(signature))
}
