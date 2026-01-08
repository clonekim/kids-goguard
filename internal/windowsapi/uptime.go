package windowsapi

import (
	"syscall"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetTickCount64 = kernel32.NewProc("GetTickCount64")
)

// GetUptimeMS - 시스템 가동 시간 (밀리초)
func GetUptimeMS() uint64 {
	ret, _, _ := procGetTickCount64.Call()
	return uint64(ret)
}

// GetUptimeSeconds - 시스템 가동 시간 (초)
func GetUptimeSeconds() uint64 {
	return GetUptimeMS() / 1000
}
