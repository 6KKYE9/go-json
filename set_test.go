package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSplitPathEscaped(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{`a."b.c".0`, []string{"a", "b.c", "0"}},
		{`a.\.b`, []string{"a", ".b"}},
	}
	for _, c := range cases {
		got := splitPath(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("splitPath(%q)=%v want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("splitPath(%q)[%d]=%q want %q", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestSetPathExisting(t *testing.T) {
	v, err := loadAny(writeSample(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := setPath(v, []string{"user", "age"}, float64(20)); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, v, "user.age"); got != float64(20) {
		t.Errorf("set age=%v", got)
	}
}

func TestSetPathCreateNested(t *testing.T) {
	v, _ := loadAny(writeSample(t))
	if err := setPath(v, []string{"user", "meta", "vip"}, true); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, v, "user.meta.vip"); got != true {
		t.Errorf("set nested=%v", got)
	}
}

func TestSetPathOutOfRange(t *testing.T) {
	v, _ := loadAny(writeSample(t))
	if err := setPath(v, []string{"items", "9"}, "x"); err == nil {
		t.Error("越界数组下标应报错")
	}
}

func TestLoadAnyBOM(t *testing.T) {
	p := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(p, []byte("\xef\xbb\xbf{\"a\":1}"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := loadAny(p)
	if err != nil {
		t.Fatal(err)
	}
	m := v.(map[string]interface{})
	if m["a"] != float64(1) {
		t.Errorf("BOM 未剥离: %v", m)
	}
}
