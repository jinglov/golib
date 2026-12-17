package utils

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"time"
)

const (
	DATETIME_FORMAT = "2006-01-02 15:04:05"
)

// Byte2Int32 将 b 按大端序解析为 int32；输入无效或长度不足时返回零值。
func Byte2Int32(b []byte) int32 {
	buf := bytes.NewBuffer(b)
	var i int32
	binary.Read(buf, binary.BigEndian, &i)
	return i
}

// String2Int64 将十进制字符串解析为 int64；解析失败时返回零值。
func String2Int64(b string) int64 {
	i, error := strconv.Atoi(b)
	if error != nil {
		return 0
	}
	return int64(i)
}

// String2Int32 将十进制字符串解析为 int32；解析失败时返回零值。
func String2Int32(b string) int32 {
	i, error := strconv.Atoi(b)
	if error != nil {
		return 0
	}
	return int32(i)
}

// String2Int 将十进制字符串解析为 int；解析失败时返回零值。
func String2Int(b string) int {
	i, error := strconv.Atoi(b)
	if error != nil {
		return 0
	}
	return i
}

// String2Float32 将字符串解析为 float32；解析失败时返回零值。
func String2Float32(b string) float32 {
	var f float64
	var err error
	f, err = strconv.ParseFloat(b, 32)
	if err != nil {
		return 0
	}
	return float32(f)
}

var DATETEIM = []string{
	"2006-01-02 15:04:05",
	"2006-01-02",
	"2006-1-2 15:4:5",
	"2006-1-2",
	"2006/01/02 15:04:05",
	"2006/01/02",
	"2006/1/2 15:4:5",
	"2006/1/2",
	"2006-01-02T15:04:05Z",
}

// FormatDateType 使用 DATETEIM 中定义的日期格式解析 dateTime。
func FormatDateType(dateTime string) (tm time.Time, err error) {
	for _, tf := range DATETEIM {
		tm, err = time.Parse(tf, dateTime)
		if err == nil && !tm.IsZero() {
			return
		}
	}
	return
}
