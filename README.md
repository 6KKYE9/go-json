# go-json

命令行里快速看 JSON 用的小工具：美化、校验、按路径取值、看类型与长度。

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
go run . type sample.json items      # 输出 array
go run . len sample.json items       # 输出 2
go run . set sample.json user.age 20          # 改值并写回原文件
go run . set sample.json user.age 20 -o out.json  # 写到另一个文件
cat sample.json | go run . fmt -             # 从 stdin 读
```

子命令：

| 命令 | 说明 |
|------|------|
| `fmt <文件>` | 缩进美化输出到 stdout |
| `check <文件>` | 校验是否为合法 JSON（非法时给出出错行/列和上下文） |
| `get <文件> <路径>` | 按点路径取值，如 `user.name`、`items.0.id` |
| `type <文件> <路径>` | 打印路径值的类型（object/array/number/string/bool/null） |
| `len <文件> <路径>` | 打印数组/对象的长度 |
| `set <文件> <路径> <JSON值> [-o 输出]` | 把某路径设为给定值并写回（`-o` 可指定输出文件，省略则覆盖原文件） |

`fmt` 和 `check` 的文件参数传 `-` 时改从标准输入读，方便接管道；`fmt`/`set` 的 `-o` 指定输出文件。

实现上几个点：

- `get` / `type` / `len` 的路径用 `.` 分隔，数组用数字下标（从 0 起），例如 `items.0.title`。
- 键名里如果本身含点，用引号包裹即可，例如 `"dot.key"`（也可用 `\` 转义）。
- 取值时把 JSON 解析成 `map[string]interface{}` / `[]interface{}` 的嵌套结构，逐段往下走。
- `check` 遇到非法 JSON 会利用 `json.SyntaxError` 的偏移量换算出「第几行第几列」，并截取附近内容方便定位。
- 取出来如果是对象或数组，会再美化打印；是标量就直接输出，方便接进管道。

排查接口返回、抽查配置文件时很实用，不用再开在线格式化网页。
