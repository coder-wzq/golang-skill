# golang-skill

Go 语言开发常用技巧与进阶代码示例集合。

## 目录结构

| 包 | 说明 |
|---|------|
| `stringutil` | 字符串常用操作 |
| `timeutil` | 时间处理技巧 |
| `intutil` | 数值类型工具 |
| `sliceutil` | 切片操作 (泛型) |
| `maputil` | Map 操作 (泛型) |
| `concurrency` | 并发模式：Worker Pool、ErrGroup、限流器 |
| `ginmiddleware` | Gin 中间件：日志、限流、Recovery、JWT、CORS |
| `validation` | 参数校验：go-playground/validator |
| `errhandling` | 错误处理最佳实践 |
| `functional` | 函数式编程：Map/Filter/Reduce |
| `reflectutil` | 反射工具：结构体拷贝、Tag解析 |
| `pattern` | 设计模式：单例、观察者、选项模式 |

## 快速开始

```bash
go mod tidy
go test ./...
```

## 第三方库

- [gin](https://github.com/gin-gonic/gin) — HTTP 框架
- [validator](https://github.com/go-playground/validator) — 参数校验
- [lo](https://github.com/samber/lo) — 泛型工具库 (类似 lodash)
- [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync) — 并发原语 (ErrGroup, Semaphore, SingleFlight)
- [golang.org/x/time](https://pkg.go.dev/golang.org/x/time) — 限流器 (Rate Limiter)
