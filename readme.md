# rotate

Go 泛型批次轮转库。将持续流入的数据按批次积累，在批次满或定时到达时通过回调一次性输出，适用于批量入库、批量推送等场景。

## 特性

- 泛型支持，任意数据类型
- 并发安全，通过 channel 串行化内部状态
- 批次满自动旋转 + 可配置的定时自动旋转
- 支持手动立即旋转

## 安装

```bash
go get github.com/zlyuancn/rotate
```

## 快速开始

```go
package main

import (
	"fmt"
	"time"

	"github.com/zlyuancn/rotate"
)

func callback(values []int) {
	fmt.Println(values)
}

func main() {
	r := rotate.NewRotate(callback)
	for i := 0; i < 3; i++ {
		r.Add(i)
	}

	time.Sleep(1500 * time.Millisecond)

	for i := 0; i < 13; i++ {
		r.Add(i)
	}

	time.Sleep(2 * time.Second)
}
```

## 配置

```go
conf := &rotate.RotateConf{
	BatchSize:       10,            // 批次大小，达到后自动旋转（最小 10）
	AutoRotateTime:  time.Second,   // 自动旋转间隔（最小 1s）
	CloseAutoRotate: false,         // 是否关闭自动旋转
}
rotate.NewRotateWithConf(conf, callback)
```

| 字段 | 默认值 | 说明 |
|------|--------|------|
| `BatchSize` | `10` | 批次容量 |
| `AutoRotateTime` | `1s` | 自动旋转间隔 |
| `CloseAutoRotate` | `false` | 关闭自动旋转 |

## API

| 方法 | 说明 |
|------|------|
| `NewRotate[T](callback)` | 使用默认配置创建轮转器 |
| `NewRotateWithConf[T](conf, callback)` | 使用自定义配置创建轮转器 |
| `Add(a T)` | 添加数据（并发安全） |
| `Rotate()` | 立即旋转（并发安全） |

---

📚 [AI 参考文档](AI.md) — 面向 AI 辅助编程的完整技术细节
