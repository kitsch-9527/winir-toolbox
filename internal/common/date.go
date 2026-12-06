package common

import "time"

func CurrentTimeFmt() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// 时间戳格式化
func TsToTimeStr(t int64) string {
	return time.Unix(t/1000000000, 0).Format("2006-01-02 15:04:05")
}
