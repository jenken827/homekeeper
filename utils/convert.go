package utils

import (
	"fmt"
	"time"
)

// StringPtr 辅助函数：字符串指针
func StringPtr(s string) *string {
	return &s
}

// Int32Ptr 辅助函数：int32指针
func Int32Ptr(i int32) *int32 {
	return &i
}

// Int64Ptr 辅助函数：int64指针
func Int64Ptr(i int64) *int64 {
	return &i
}

// Float64Ptr 辅助函数：float64指针
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr 辅助函数：bool指针
func BoolPtr(b bool) *bool {
	return &b
}

func Uint32Ptr(u uint32) *uint32 {
	return &u
}

func Uint64Ptr(u uint64) *uint64 {
	return &u
}

// EnumPtr 泛型辅助函数：枚举类型转int32指针
// 支持所有枚举类型，返回*int32以便与protobuf的optional int32字段兼容
func EnumPtr[T ~int32](v T) *int32 {
	p := int32(v)
	return &p
}

// ParseFlexibleDate 灵活解析日期字符串，支持多种格式
// 统一提取日期部分，返回本地时区当天0点，避免UTC时区偏移导致日期错乱
func ParseFlexibleDate(dateStr string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05.000",    // Dart DateTime.toIso8601String()
		"2006-01-02T15:04:05",        // ISO 8601 无时区
		"2006-01-02",                  // 仅日期
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, dateStr); err == nil {
			// 提取日期部分，用本地时区重新构造当天0点
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
