package rotate

import (
	"time"
)

// 最小批次大小
const minBatchSize = 10

// 最小自动旋转时间
const minAutoRotateTime = time.Second

var defRotateConf = &RotateConf{
	BatchSize:       minBatchSize,
	AutoRotateTime:  minAutoRotateTime,
	CloseAutoRotate: false,
}

type RotateConf struct {
	BatchSize       int           // 批次大小, 达到批次自动旋转
	AutoRotateTime  time.Duration // 自动旋转时间
	CloseAutoRotate bool          // 是否关闭自动旋转
}

func (conf *RotateConf) Check() {
	if conf.BatchSize < minBatchSize {
		conf.BatchSize = minBatchSize
	}
	if conf.AutoRotateTime < minAutoRotateTime {
		conf.AutoRotateTime = minAutoRotateTime
	}
}
