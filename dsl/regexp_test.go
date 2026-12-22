package dsl

import (
	"testing"
)

func TestRegexpMatch(t *testing.T) {
	p := `(?P<first>[a-zA-Z]+) and (?P<Last>[a-zA-Z]+)`
	bss, err := RegexpMatch(p, "Tacos and queso")
	if err != nil {
		t.Fatal(err)
	}

	if len(bss) != 1 {
		t.Fatal(bss)
	}
	bs := bss[0]

	if x, have := bs["?*first"]; !have {
		t.Fatal("?*first")
	} else {
		if s, is := x.(string); !is {
			t.Fatal(x)
		} else if s != "Tacos" {
			t.Fatal(s)
		}
	}

	if x, have := bs["?Last"]; !have {
		t.Fatal("?Last")
	} else {
		if s, is := x.(string); !is {
			t.Fatal(x)
		} else if s != "queso" {
			t.Fatal(s)
		}
	}
}

func TestRegexpMatchRepeatedName(t *testing.T) {
	for _, tc := range []struct {
		pattern, input, key, want string
	}{
		{`^(?:id=(?P<ID>[0-9]+)|ref:(?P<ID>[0-9]+))$`, "id=42", "?ID", "42"},
		{`^(?:id=(?P<ID>[0-9]+)|ref:(?P<ID>[0-9]+))$`, "ref:17", "?ID", "17"},
		{`^(?P<city>東京)|(?P<city>Paris)$`, "東京", "?*city", "東京"},
		{`^(?P<ID>a)(?P<ID>b)$`, "ab", "?ID", "b"},
		{`^(?P<ID>a)(?P<ID>b*)$`, "a", "?ID", ""},
		{`^(?P<ID>a)?b$`, "b", "?ID", ""},
	} {
		t.Run(tc.input+"_"+tc.pattern, func(t *testing.T) {
			got, err := RegexpMatch(tc.pattern, tc.input)
			if err != nil || len(got) != 1 {
				t.Fatalf("RegexpMatch returned %v, %v", got, err)
			}
			if value, ok := got[0][tc.key]; !ok || value != tc.want {
				t.Errorf("got %v, want %s = %q", got, tc.key, tc.want)
			}
		})
	}
}
