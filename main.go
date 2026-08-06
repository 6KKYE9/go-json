// go-json 是 JSON 小工具。
// 子命令：
//   fmt    美化（缩进格式化），从文件读、输出到 stdout
//   check  校验是否为合法 JSON（给出出错位置）
//   get    按点路径取字段，如 a.b.0.c；数组用数字下标
//   type   打印某路径值的类型
//   len    打印某路径数组/对象的长度
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func usage() {
	fmt.Print(`go-json JSON 小工具

用法:
  go-json fmt <文件> [-o 输出]       美化输出(缩进2空格)，文件为 - 时读 stdin
  go-json check <文件>              校验是否合法(附出错位置)，- 读 stdin
  go-json get <文件> <路径>         按路径取值，如 user.name / items.0.title
  go-json type <文件> <路径>        打印路径值的类型
  go-json len <文件> <路径>         打印数组/对象长度
  go-json set <文件> <路径> <值>    把某路径设为给定 JSON 值并写回
`)
}

// readInput 读取文件；path 为 "-" 时改为读 stdin。
func readInput(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

// writeOutput 写文件；path 为空或 "-" 时输出到 stdout。
func writeOutput(path string, data []byte) error {
	if path == "" || path == "-" {
		_, err := os.Stdout.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			fmt.Println()
		}
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// loadAny 读文件并解析成任意结构；非法 JSON 时返回错误。
func loadAny(path string) (interface{}, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // 去掉 UTF-8 BOM
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// splitPath 按 "." 切分路径，但支持用引号或反斜杠转义，使键名里能含点。
// 例如 a."b.c".0 会被正确切成 ["a", "b.c", "0"]。
func splitPath(jpath string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(jpath); i++ {
		c := jpath[i]
		switch {
		case c == '\\' && i+1 < len(jpath):
			cur.WriteByte(jpath[i+1])
			i++
		case c == '"':
			inQuote = !inQuote
		case c == '.' && !inQuote:
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 || len(parts) > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

// getPath 按路径在嵌套结构里取值。
func getPath(v interface{}, parts []string) (interface{}, bool) {
	cur := v
	for _, p := range parts {
		switch node := cur.(type) {
		case map[string]interface{}:
			next, ok := node[p]
			if !ok {
				return nil, false
			}
			cur = next
		case []interface{}:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			cur = node[idx]
		default:
			return nil, false
		}
	}
	return cur, true
}

func typeName(v interface{}) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case float64:
		return "number"
	case string:
		return "string"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		return "object"
	default:
		return "unknown"
	}
}

func lengthOf(v interface{}) (int, bool) {
	switch node := v.(type) {
	case []interface{}:
		return len(node), true
	case map[string]interface{}:
		return len(node), true
	default:
		return 0, false
	}
}

func cmdFmt(path string, outPath string) {
	b, err := readInput(path)
	if err != nil {
		fmt.Println("读取失败:", err)
		os.Exit(1)
	}
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		fmt.Println("不是合法 JSON:", err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(v, "", "  ")
	if err := writeOutput(outPath, out); err != nil {
		fmt.Println("写出失败:", err)
		os.Exit(1)
	}
}

func cmdCheck(path string) {
	b, err := readInput(path)
	if err != nil {
		fmt.Println("读取失败:", err)
		os.Exit(1)
	}
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		// 尝试给出出错位置
		if se, ok := err.(*json.SyntaxError); ok {
			pos := int(se.Offset)
			line, col := offsetToLineCol(b, pos)
			ctx := snippetAround(b, pos)
			fmt.Printf("JSON 非法: %s\n位置: 第 %d 行第 %d 列 (字节 %d)\n上下文: %s\n",
				err, line, col, pos, ctx)
			os.Exit(1)
		}
		fmt.Println("不是合法 JSON:", err)
		os.Exit(1)
	}
	fmt.Println("JSON 合法 ✓")
}

// cmdSet 把某路径设为给定 JSON 值并写回文件（outPath 为空则覆盖原文件）。
func cmdSet(path, jpath, raw, outPath string) {
	v, err := loadAny(path)
	if err != nil {
		fmt.Println("读取/解析失败:", err)
		os.Exit(1)
	}
	var val interface{}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&val); err != nil {
		fmt.Println("值不是合法 JSON:", err)
		os.Exit(1)
	}
	parts := splitPath(jpath)
	if err := setPath(v, parts, val); err != nil {
		fmt.Println("设置失败:", err)
		os.Exit(1)
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Println("序列化失败:", err)
		os.Exit(1)
	}
	target := outPath
	if target == "" {
		target = path
	}
	if err := writeOutput(target, out); err != nil {
		fmt.Println("写出失败:", err)
		os.Exit(1)
	}
}

// setPath 在嵌套结构里按路径设置值，会沿途按需创建 map；数组下标必须已存在。
func setPath(v interface{}, parts []string, val interface{}) error {
	if len(parts) == 0 {
		return fmt.Errorf("路径为空")
	}
	cur := &v
	for i, p := range parts {
		last := i == len(parts)-1
		switch node := (*cur).(type) {
		case map[string]interface{}:
			if last {
				node[p] = val
			} else {
				next, ok := node[p]
				if !ok {
					next = map[string]interface{}{}
					node[p] = next
				}
				cur = &next
			}
		case []interface{}:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(node) {
				return fmt.Errorf("数组下标越界或非法: %s", p)
			}
			if last {
				node[idx] = val
			} else {
				cur = &node[idx]
			}
		default:
			return fmt.Errorf("路径中间节点不是对象/数组: %s", p)
		}
	}
	return nil
}

// offsetToLineCol 把字节偏移换算成行号/列号（从 1 开始）。
func offsetToLineCol(b []byte, offset int) (int, int) {
	if offset > len(b) {
		offset = len(b)
	}
	line, col := 1, 1
	for i := 0; i < offset; i++ {
		if b[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

// snippetAround 取偏移位置前后各 20 字节，超出部分截断。
func snippetAround(b []byte, offset int) string {
	start := offset - 20
	if start < 0 {
		start = 0
	}
	end := offset + 20
	if end > len(b) {
		end = len(b)
	}
	return string(b[start:end])
}

func cmdGet(path, jpath string) {
	v, err := loadAny(path)
	if err != nil {
		fmt.Println("读取/解析失败:", err)
		os.Exit(1)
	}
	parts := splitPath(jpath)
	val, ok := getPath(v, parts)
	if !ok {
		fmt.Println("路径不存在:", jpath)
		os.Exit(1)
	}
	switch val.(type) {
	case map[string]interface{}, []interface{}:
		out, _ := json.MarshalIndent(val, "", "  ")
		fmt.Println(string(out))
	default:
		fmt.Printf("%v\n", val)
	}
}

func cmdType(path, jpath string) {
	v, err := loadAny(path)
	if err != nil {
		fmt.Println("读取/解析失败:", err)
		os.Exit(1)
	}
	parts := splitPath(jpath)
	val, ok := getPath(v, parts)
	if !ok {
		fmt.Println("路径不存在:", jpath)
		os.Exit(1)
	}
	fmt.Println(typeName(val))
}

func cmdLen(path, jpath string) {
	v, err := loadAny(path)
	if err != nil {
		fmt.Println("读取/解析失败:", err)
		os.Exit(1)
	}
	parts := splitPath(jpath)
	val, ok := getPath(v, parts)
	if !ok {
		fmt.Println("路径不存在:", jpath)
		os.Exit(1)
	}
	n, ok := lengthOf(val)
	if !ok {
		fmt.Println("该路径不是数组或对象，无法取长度:", jpath)
		os.Exit(1)
	}
	fmt.Println(n)
}

func main() {
	if len(os.Args) < 3 {
		usage()
		return
	}
	cmd := os.Args[1]
	path := os.Args[2]
	// 通用 -o 输出参数（fmt/set 用）
	outPath := ""
	for i := 3; i < len(os.Args); i++ {
		if os.Args[i] == "-o" && i+1 < len(os.Args) {
			outPath = os.Args[i+1]
			i++
		}
	}
	switch cmd {
	case "fmt":
		cmdFmt(path, outPath)
	case "check":
		cmdCheck(path)
	case "get":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-json get <文件> <路径>")
			return
		}
		cmdGet(path, os.Args[3])
	case "type":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-json type <文件> <路径>")
			return
		}
		cmdType(path, os.Args[3])
	case "len":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-json len <文件> <路径>")
			return
		}
		cmdLen(path, os.Args[3])
	case "set":
		if len(os.Args) < 5 {
			fmt.Println("用法: go-json set <文件> <路径> <JSON值> [-o 输出]")
			return
		}
		cmdSet(path, os.Args[3], os.Args[4], outPath)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", cmd)
		usage()
	}
}
