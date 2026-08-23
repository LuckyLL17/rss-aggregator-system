package service

import "time"

// timeNowUTC 返回当前 UTC 时间。集中封装便于测试 mock。
func timeNowUTC() time.Time {
	return time.Now().UTC()
}
