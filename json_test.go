package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `{
  "user": { "name": "小明", "age": 18 },
  "items": [ { "id": 1, "title": "苹果" }, { "id": 2, "title": "香蕉" } ],
  "dot.key": "带点的键",
  "flag": true,
  "note": null
}`

func writeSample(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "s.json")
	if err := os.WriteFile(p, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGetSimple(t *testing.T) {
	p := writeSample(t)
	v, err := loadAny(p)
	if err != nil {
		t.Fatalf("loadAny: %v", err)
	}
	val, ok := getPath(v, splitPath("user.name"))
	if !ok || val != "小明" {
		t.Fatalf("user.name 应为 小明, got %v ok=%v", val, ok)
	}
}

func TestGetArrayIndex(t *testing.T) {
	p := writeSample(t)
	v, _ := loadAny(p)
	val, ok := getPath(v, splitPath("items.1.title"))
	if !ok || val != "香蕉" {
		t.Fatalf("items.1.title 应为 香蕉, got %v ok=%v", val, ok)
	}
}

func TestGetDottedKey(t *testing.T) {
	p := writeSample(t)
	v, _ := loadAny(p)
	// 键名含点，用引号包裹避免被切分
	val, ok := getPath(v, splitPath(`"dot.key"`))
	if !ok || val != "带点的键" {
		t.Fatalf("\"dot.key\" 应为 带点的键, got %v ok=%v", val, ok)
	}
}

func TestGetMissingPath(t *testing.T) {
	p := writeSample(t)
	v, _ := loadAny(p)
	if _, ok := getPath(v, splitPath("user.xxx")); ok {
		t.Fatal("不存在的路径应返回 false")
	}
}

func TestTypeName(t *testing.T) {
	p := writeSample(t)
	v, _ := loadAny(p)
	if got := typeName(mustGet(t, v, "user")); got != "object" {
		t.Fatalf("user 类型应为 object, got %s", got)
	}
	if got := typeName(mustGet(t, v, "items")); got != "array" {
		t.Fatalf("items 类型应为 array, got %s", got)
	}
	if got := typeName(mustGet(t, v, "user.age")); got != "number" {
		t.Fatalf("age 类型应为 number, got %s", got)
	}
}

func TestLength(t *testing.T) {
	p := writeSample(t)
	v, _ := loadAny(p)
	n, ok := lengthOf(mustGet(t, v, "items"))
	if !ok || n != 2 {
		t.Fatalf("items 长度应为 2, got %d ok=%v", n, ok)
	}
	if _, ok := lengthOf(mustGet(t, v, "user.name")); ok {
		t.Fatal("字符串不应有长度")
	}
}

func TestCheckValidAndInvalid(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`{"a":1}`), 0o644)
	if _, err := loadAny(good); err != nil {
		t.Fatalf("合法 JSON 应解析通过: %v", err)
	}

	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`{"a":1,}`), 0o644)
	_, err := loadAny(bad)
	if err == nil {
		t.Fatal("非法 JSON 应返回错误")
	}
	// 确认是语法错误且能给出偏移
	if _, ok := err.(*json.SyntaxError); !ok {
		t.Fatalf("应为 json.SyntaxError, got %T", err)
	}
}

func TestOffsetToLineCol(t *testing.T) {
	b := []byte("abc\ndef\nghi")
	line, col := offsetToLineCol(b, 5) // 'e' 在 第2行第2列
	if line != 2 || col != 2 {
		t.Fatalf("offset 5 应 行2列2, got 行%d列%d", line, col)
	}
}

func mustGet(t *testing.T, v interface{}, path string) interface{} {
	t.Helper()
	val, ok := getPath(v, splitPath(path))
	if !ok {
		t.Fatalf("路径 %s 不存在", path)
	}
	return val
}

// 确保测试文件自身能编译（占位，避免仅导入未使用）
var _ = strings.TrimSpace
