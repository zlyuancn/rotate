批次轮转工具

# 示例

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

# 自定义配置

```go
conf := &rotate.RotateConf{
	BatchSize:       10, // 批次大小, 达到批次自动旋转
	AutoRotateTime:  time.Second, // 自动旋转时间
	CloseAutoRotate: false, // 是否关闭自动旋转
}
rotate.NewRotateWithConf(conf, callback)
```
