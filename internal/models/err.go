package models

import "jenken827.com/jenken827/money-tracker/proto/gen/native"

// Err 错误类型
type Err struct {
	E error
	C native.RespCode
}
