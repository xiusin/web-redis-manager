package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizePattern(t *testing.T) {
	cases := map[string]string{
		"":        "*",
		"  ":      "*",
		"user":    "*user*",
		"user:*":  "user:*",
		"a?b":     "a?b",
		"[ab]c":   "[ab]c",
		" user:*": "user:*",
	}
	for in, want := range cases {
		if got := normalizePattern(in); got != want {
			t.Fatalf("normalizePattern(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseExportDocument(t *testing.T) {
	valid := `{"format":"rdm-export","version":1,"db":0,"keys":[{"key":"a","type":"string","ttl":-1,"data":"v"}]}`
	doc, err := parseExportDocument(valid)
	if err != nil {
		t.Fatalf("valid doc rejected: %v", err)
	}
	if len(doc.Keys) != 1 || doc.Keys[0].Key != "a" {
		t.Fatalf("unexpected doc: %+v", doc)
	}

	bad := []string{
		"",
		"not json",
		`{"format":"other","version":1,"keys":[{"key":"a","type":"string"}]}`,
		`{"format":"rdm-export","version":99,"keys":[{"key":"a","type":"string"}]}`,
		`{"format":"rdm-export","version":1,"keys":[]}`,
		`{"format":"rdm-export","version":1,"keys":[{"key":"","type":"string"}]}`,
		`{"format":"rdm-export","version":1,"keys":[{"key":"a"}]}`,
	}
	for _, raw := range bad {
		if _, err := parseExportDocument(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

func TestNumberText(t *testing.T) {
	// JSON 里的 9.25 经过 UseNumber 后是 json.Number, 不能被写成 9.250000
	if got := numberText(json.Number("9.25")); got != "9.25" {
		t.Fatalf("numberText(json.Number) = %q", got)
	}
	// 整数值不带 .0, 也不能变成科学计数法
	if got := numberText(float64(1000000)); got != "1000000" {
		t.Fatalf("numberText(float 1e6) = %q", got)
	}
	if got := numberText(float64(3.75)); got != "3.75" {
		t.Fatalf("numberText(3.75) = %q", got)
	}
	if got := numberText(nil); got != "" {
		t.Fatalf("numberText(nil) = %q", got)
	}
	if got := numberText("plain"); got != "plain" {
		t.Fatalf("numberText(string) = %q", got)
	}
}

func TestCountEntryItems(t *testing.T) {
	if n := countEntryItems(exportEntry{Type: "string", Data: "x"}); n != 1 {
		t.Fatalf("string count = %d", n)
	}
	if n := countEntryItems(exportEntry{Type: "list", Data: []interface{}{"a", "b"}}); n != 2 {
		t.Fatalf("list count = %d", n)
	}
	if n := countEntryItems(exportEntry{Type: "hash", Data: "unexpected"}); n != 0 {
		t.Fatalf("bad data count = %d", n)
	}
}

func TestPairMapsKeepsScorePrecision(t *testing.T) {
	// 导出的 zset 分值以字符串形式保存, 手写文件里给数字也要能导入
	var data []interface{}
	if err := json.Unmarshal([]byte(`[{"member":"a","score":"9.25"},{"member":"b","score":1000000}]`), &data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	got := map[string]string{}
	for _, p := range data {
		m, _ := p.(map[string]interface{})
		got[toString(m["member"])] = numberText(m["score"])
	}
	if got["a"] != "9.25" || got["b"] != "1000000" {
		t.Fatalf("score precision lost: %+v", got)
	}
	if strings.Contains(got["b"], "e+") {
		t.Fatalf("score became scientific notation: %q", got["b"])
	}
}

func TestStreamEntries(t *testing.T) {
	raw := []interface{}{
		[]interface{}{[]byte("1-1"), []interface{}{[]byte("f"), []byte("v")}},
	}
	got := streamEntries(raw)
	if len(got) != 1 || got[0]["id"] != "1-1" {
		t.Fatalf("streamEntries = %+v", got)
	}
	fields, _ := got[0]["fields"].([]string)
	if len(fields) != 2 || fields[0] != "f" || fields[1] != "v" {
		t.Fatalf("fields = %+v", fields)
	}
	// 非法结构不能 panic
	if len(streamEntries("bad")) != 0 {
		t.Fatal("streamEntries should tolerate bad input")
	}
}

func TestBase64RoundTrip(t *testing.T) {
	raw := []byte{0x00, 0xff, 0x10, 'a'}
	decoded, err := base64Decode(base64Std(raw))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(decoded) != string(raw) {
		t.Fatalf("round trip mismatch: %v", decoded)
	}
	if _, err := base64Decode("!!!not-base64!!!"); err == nil {
		t.Fatal("expected error for invalid base64")
	}
}
