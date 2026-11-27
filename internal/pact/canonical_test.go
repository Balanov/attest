package pact

import (
	"encoding/json"
	"testing"
)

func TestCanonicalSortsKeysAndOmitsWhitespace(t *testing.T) {
	var value map[string]any
	raw := []byte(`{"b":1,"a":{"z":true,"y":[3,2,1]},"c":null}`)
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	got := Canonical(value)
	want := `{"a":{"y":[3,2,1],"z":true},"b":1,"c":null}`
	if got != want {
		t.Fatalf("canonical mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestCanonicalPrintsIntegersWithoutFraction(t *testing.T) {
	var value map[string]any
	if err := json.Unmarshal([]byte(`{"price":129.0,"fee":8.5,"big":1000000}`), &value); err != nil {
		t.Fatal(err)
	}
	got := Canonical(value)
	want := `{"big":1000000,"fee":8.5,"price":129}`
	if got != want {
		t.Fatalf("canonical mismatch: got %s want %s", got, want)
	}
}

func TestDigestIsStableAndTagged(t *testing.T) {
	d := Digest(map[string]any{"a": float64(1)})
	if len(d) != len("sha256:")+64 {
		t.Fatalf("unexpected digest length: %s", d)
	}
	if d != Digest(map[string]any{"a": float64(1)}) {
		t.Fatal("digest is not stable")
	}
	if d == Digest(map[string]any{"a": float64(2)}) {
		t.Fatal("digest does not depend on content")
	}
}
