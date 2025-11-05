package rotate

import (
	"time"
)

// 旋转器
type IRotator[T any] interface {
	// 添加数据
	Add(a T)
	// 立即旋转
	Rotate()
}

type rotate[T any] struct {
	batchSize int // 批次大小
	batch     []T // 批次数据
	offset    int // 批次位置偏移

	channel      chan T        // 通道, 用于并发转单线程
	rotateSignal chan struct{} // 旋转信号, 用于转单线程

	autoRotateTime  time.Duration // 自动旋转时间
	closeAutoRotate bool          // 是否关闭自动旋转

	callback func(values []T) // 回调
}

func NewRotate[T any](callback func(values []T)) IRotator[T] {
	return NewRotateWithConf(defRotateConf, callback)
}

func NewRotateWithConf[T any](conf *RotateConf, callback func(values []T)) IRotator[T] {
	conf.Check()

	r := &rotate[T]{
		batchSize: conf.BatchSize,
		batch:     make([]T, conf.BatchSize),

		channel:      make(chan T),
		rotateSignal: make(chan struct{}),

		autoRotateTime:  conf.AutoRotateTime,
		closeAutoRotate: conf.CloseAutoRotate,

		callback: callback,
	}

	go r.start()
	go r.startAutoRotate()
	return r
}

func (r *rotate[T]) Add(a T) {
	r.channel <- a
}

func (r *rotate[T]) Rotate() {
	r.rotateSignal <- struct{}{}
}

// 开始
func (r *rotate[T]) start() {
	for {
		select {
		case <-r.rotateSignal:
			r.startRotate()
		case a := <-r.channel:
			r.add(a)
		}
	}
}

// 开始自动旋转
func (r *rotate[T]) startAutoRotate() {
	if r.closeAutoRotate {
		return
	}

	t := time.NewTicker(r.autoRotateTime)
	for {
		select {
		case <-t.C:
			r.Rotate()
		}
	}
}

// 添加数据, 这个函数必须是单线程运行的
func (r *rotate[T]) add(a T) {
	r.batch[r.offset] = a
	r.offset++

	// 检查批次
	if r.offset == r.batchSize {
		r.startRotate()
	}
}

// 开始旋转, 这个函数必须是单线程运行的
func (r *rotate[T]) startRotate() {
	if r.offset == 0 {
		return
	}

	// 获取数据
	data := r.batch[:r.offset]

	// 重设数据
	r.batch = make([]T, r.batchSize)
	r.offset = 0

	// 回调
	go r.callback(data)
}
