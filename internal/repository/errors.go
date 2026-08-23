package repository

import "errors"

// 仓储层共享错误，避免在多个文件中重复声明。
var (
	// ErrNotFound 表示未找到对应记录。
	ErrNotFound = errors.New("record not found")
	// ErrDuplicate 表示唯一约束冲突（例如订阅源已存在）。
	ErrDuplicate = errors.New("duplicate record")
	// ErrInvalidArgument 表示调用方传入非法参数。
	ErrInvalidArgument = errors.New("invalid argument")
)
