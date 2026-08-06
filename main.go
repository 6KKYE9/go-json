// go-json 是一个纯标准库实现的 JSON 小工具。
// 子命令：
//   fmt    美化（缩进格式化），从文件读、输出到 stdout
//   check  校验是否为合法 JSON
//   get    按点路径取字段，如 a.b.0.c；数组用数字下标
// 依赖只有 encoding/json、fmt、os、strings。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func usage() {
	fmt.Print(`go-json JSON 小工具

用法:
  go-json fmt <文件>               美化输出(缩进2空格)
  go-json check <文件>             校验是否合法
  go-json get <文件> <路径>        按路径取值，如 user.name / items.0.id
`)
}

// loadAny 读文件并解析成任意结构；非法 JSON 时返回错误。
func loadAny(path string) (interface{}, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// getPath 按 "a.b.0.c" 这样的路径在嵌套结构里取值。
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
			idx := -1
			fmt.Sscanf(p, "%d", &idx)
			if idx < 0 || idx >= len(node) {
				return nil, false
			}
			cur = node[idx]
		default:
			return nil, false
		}
	}
	return cur, true
}

func cmdFmt(path string) {
	b, err := os.ReadFile(path)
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
	fmt.Println(string(out))
}

func cmdCheck(path string) {
	if _, err := loadAny(path); err != nil {
		fmt.Println("校验失败:", err)
		os.Exit(1)
	}
	fmt.Println("JSON 合法 ✓")
}

func cmdGet(path, jpath string) {
	v, err := loadAny(path)
	if err != nil {
		fmt.Println("读取/解析失败:", err)
		os.Exit(1)
	}
	parts := strings.Split(jpath, ".")
	val, ok := getPath(v, parts)
	if !ok {
		fmt.Println("路径不存在:", jpath)
		os.Exit(1)
	}
	// 如果取出的还是对象/数组，再美化一下；否则直接打印。
	switch val.(type) {
	case map[string]interface{}, []interface{}:
		out, _ := json.MarshalIndent(val, "", "  ")
		fmt.Println(string(out))
	default:
		fmt.Printf("%v\n", val)
	}
}

func main() {
	if len(os.Args) < 3 {
		usage()
		return
	}
	cmd := os.Args[1]
	path := os.Args[2]
	switch cmd {
	case "fmt":
		cmdFmt(path)
	case "check":
		cmdCheck(path)
	case "get":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-json get <文件> <路径>")
			return
		}
		cmdGet(path, os.Args[3])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", cmd)
		usage()
	}
}
