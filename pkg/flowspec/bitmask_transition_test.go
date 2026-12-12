package flowspec

import (
	"encoding/json"
	"testing"
)

func TestDetachedOperatorRetainsExplicitEqual(t *testing.T) {
	spec := wireGenericSpec(t, []byte{9, 0x81, 0x02})
	kept := spec.OpVal[0].Op
	if !kept.MatchBit || kept.EQBit {
		t.Fatalf("initial operator = %+v, want MatchBit=true and EQBit=false", *kept)
	}
	const input = `{"type":3,"op_val_pairs":[{"operator":{"equal":true},"operator":null}]}`
	if err := json.Unmarshal([]byte(input), spec); err != nil {
		t.Fatal(err)
	}
	if spec.SpecType != 3 || spec.OpVal[0].Op != nil {
		t.Fatalf("decoded spec = %+v, want type 3 with a detached operator", spec)
	}
	if !kept.MatchBit || !kept.EQBit {
		t.Errorf("detached operator = %+v, want MatchBit=true and EQBit=true", *kept)
	}
}

func TestBitmaskToNumericMerge(t *testing.T) {
	for _, tc := range []struct {
		name, input      string
		detached, gt, eq bool
	}{
		{"detached explicit comparisons", `{"operator":{"greater_than":true,"EQBit":true},"operator":null}`, true, true, true},
		{"detached omitted comparisons", `{"operator":null}`, true, false, false},
		{"detached cleared comparisons", `{"operator":{"greater_than":false,"equal":false},"operator":null}`, true, false, false},
		{"attached inherited comparisons", `{"operator":{"equal":null}}`, false, true, true},
		{"attached cleared comparisons", `{"operator":{"GTBit":false,"equal":false}}`, false, false, false},
		{"attached last key wins", `{"operator":{"GTBit":false,"greater_than":true,"equal":false}}`, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := wireGenericSpec(t, []byte{12, 0x83, 2})
			kept := spec.OpVal[0].Op
			if err := json.Unmarshal([]byte(`{"type":3,"op_val_pairs":[`+tc.input+`]}`), spec); err != nil {
				t.Fatal(err)
			}
			if (spec.OpVal[0].Op == nil) != tc.detached || kept.GTBit != tc.gt || kept.EQBit != tc.eq || kept.NotBit != tc.detached || kept.MatchBit != tc.detached {
				t.Fatalf("unexpected operator %+v, pair %+v", kept, spec.OpVal[0])
			}
		})
	}
}

func TestBitmaskTypeAfterInvalidOperator(t *testing.T) {
	spec := wireGenericSpec(t, []byte{9, 0x81, 2})
	want := *spec.OpVal[0].Op
	if err := json.Unmarshal([]byte(`{"op_val_pairs":[{"operator":{"equal":"x"}}],"type":3}`), spec); err == nil {
		t.Fatal("expected invalid comparison error")
	}
	if spec.SpecType != 9 || *spec.OpVal[0].Op != want {
		t.Fatalf("type %d, operator %+v, want type 9 with %+v", spec.SpecType, spec.OpVal[0].Op, want)
	}
}

func TestBitmaskJSONByValue(t *testing.T) {
	spec := wireGenericSpec(t, []byte{9, 0x83, 2})
	want, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(*spec)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("value %s, pointer %s", got, want)
	}
}

func TestNumericTypeAfterInvalidBitmask(t *testing.T) {
	spec := wireGenericSpec(t, []byte{3, 0x81, 6})
	want := *spec.OpVal[0].Op
	if err := json.Unmarshal([]byte(`{"op_val_pairs":[{"operator":{"match":true,"equal":"x"}}],"type":9}`), spec); err == nil {
		t.Fatal("expected invalid comparison error")
	}
	if spec.SpecType != 3 || *spec.OpVal[0].Op != want {
		t.Fatalf("type %d, operator %+v, want type 3 with %+v", spec.SpecType, spec.OpVal[0].Op, want)
	}
}
