# AI 参考文档 — rotate 包

> 本文档面向 AI 辅助编程工具，提供包的完整技术细节，供 AI 在协助开发时参考。

## 概述

`rotate` 是一个 Go 泛型批次轮转库。它将持续流入的数据按批次积累，在满足条件时（批次满或定时触发）将整批数据通过回调一次性输出。

**核心价值**：将高频、零散的数据写入转化为低频、批量的回调处理，适用于批量入库、批量推送等场景。

## 模块结构

| 文件 | 职责 |
|------|------|
| `data_rotate.go` | 核心轮转器实现：`IRotator` 接口、`rotate` 结构体、所有业务逻辑 |
| `conf.go` | 配置：`RotateConf` 结构体、默认值、校验逻辑 |
| `example/main.go` | 使用示例 |

## 类型与接口

### `IRotator[T any]` 接口

```go
type IRotator[T any] interface {
    Add(a T)    // 添加一条数据（并发安全）
    Rotate()    // 立即触发旋转，将当前已积累的数据回调输出（并发安全）
}
```

### `RotateConf` 配置结构体

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `BatchSize` | `int` | `10`（最小值） | 批次容量，积累到该数量自动旋转 |
| `AutoRotateTime` | `time.Duration` | `1s`（最小值） | 自动旋转间隔，定时将未满批次也输出 |
| `CloseAutoRotate` | `bool` | `false` | 关闭自动旋转，仅靠批次满或手动 `Rotate()` 触发 |

`Check()` 方法会强制将不合法的值修正为最小值。

### `rotate[T any]` 内部结构体（未导出）

| 字段 | 说明 |
|------|------|
| `batch []T` | 预分配的批次缓冲区，大小 = BatchSize |
| `offset int` | 当前批次写入位置（已使用数量） |
| `channel chan T` | 数据输入通道，实现并发 → 单线程的串行化 |
| `rotateSignal chan struct{}` | 旋转信号通道，手动触发旋转时使用 |
| `callback func(values []T)` | 旋转时调用的回调函数 |

## 核心流程

```
并发调用 Add(v) ──→ channel ──→ start() goroutine 串行消费
                                      │
                         ┌────────────┴────────────┐
                         │                         │
                    收到 rotateSignal          收到数据 v
                         │                         │
                    startRotate()             add(v)
                         │                         │
                    offset>0? ──Yes──→       offset==batchSize?
                    回调+重置缓冲               │
                                               Yes → startRotate()
                                                    回调+重置缓冲
```

### 关键设计点

1. **并发安全**：所有外部调用（`Add`、`Rotate`）通过 channel 串行化到单个 `start()` goroutine，内部状态无需加锁。

2. **预分配缓冲**：`batch` 在创建时按 `BatchSize` 预分配，每次旋转后重新 `make`，避免扩容开销。

3. **回调异步执行**：`startRotate()` 中使用 `go r.callback(data)` 调用回调，不阻塞轮转主循环。注意：回调的并发安全由使用者自行保证。

4. **空旋转忽略**：`startRotate()` 在 `offset == 0` 时直接返回，不会回调空切片。

5. **自动旋转**：独立的 `startAutoRotate()` goroutine 通过 `time.Ticker` 定时发送旋转信号，`CloseAutoRotate=true` 时该 goroutine 立即退出。

## 构造函数

```go
// 使用默认配置
func NewRotate[T any](callback func(values []T)) IRotator[T]

// 使用自定义配置
func NewRotateWithConf[T any](conf *RotateConf, callback func(values []T)) IRotator[T]
```

两个构造函数都会启动两个后台 goroutine（`start` + `startAutoRotate`）。

## 注意事项

- **无关闭/停止机制**：当前实现没有提供 `Close()` 或 `Stop()` 方法，创建后 goroutine 会一直运行。
- **回调切片生命周期**：回调收到的 `[]T` 切片是旋转时新创建的，与内部缓冲区无共享，可安全持有。
- **channel 阻塞风险**：`Add()` 和 `Rotate()` 是阻塞的（往无缓冲 channel 发送），如果 `start()` goroutine 消费不及时，调用方会被阻塞。
- **最小值限制**：`BatchSize` 最小为 10，`AutoRotateTime` 最小为 1s，低于此值会被 `Check()` 修正。
