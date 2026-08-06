# go-json

纯 Go 标准库实现的 JSON 小工具：美化、校验、按路径取值。在命令行里快速看一眼 JSON 内容很好用。

## 编译运行

准备一个 `sample.json`：

```json
{
  "user": { "name": "小明", "age": 18 },
  "items": [ { "id": 1, "title": "苹果" }, { "id": 2, "title": "香蕉" } ]
}
```

然后：

```powershell
go run . fmt sample.json
go run . check sample.json
go run . get sample.json user.name
go run . get sample.json items.0.title
```

## 子命令

| 命令 | 说明 |
|------|------|
| `fmt <文件>` | 缩进美化输出到 stdout |
| `check <文件>` | 校验是否为合法 JSON |
| `get <文件> <路径>` | 按点路径取值，如 `user.name`、`items.0.id` |

## 设计要点

- `get` 的路径用 `.` 分隔，数组用数字下标（从 0 起），例如 `items.0.title`。
- 取值时把 JSON 解析成 `map[string]interface{}` / `[]interface{}` 的嵌套结构，逐段往下走。
- 取出来如果是对象或数组，会再美化打印；是标量就直接输出，方便接进管道。

排查接口返回、抽查配置文件时很实用，不用再开在线格式化网页。
