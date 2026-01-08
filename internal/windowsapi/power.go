package windowsapi

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                    = syscall.NewLazyDLL("user32.dll")
	advapi32                  = syscall.NewLazyDLL("advapi32.dll")
	procExitWindowsEx         = user32.NewProc("ExitWindowsEx")
	procAdjustTokenPrivileges = advapi32.NewProc("AdjustTokenPrivileges")
	procLookupPrivilegeValue  = advapi32.NewProc("LookupPrivilegeValueW")
)

const (
	EWX_SHUTDOWN = 0x00000001
	EWX_REBOOT   = 0x00000002
	EWX_FORCE    = 0x00000004

	SE_PRIVILEGE_ENABLED    = 0x00000002
	TOKEN_ADJUST_PRIVILEGES = 0x0020
	TOKEN_QUERY             = 0x0008
)

type LUID struct {
	LowPart  uint32
	HighPart int32
}

type LUID_AND_ATTRIBUTES struct {
	Luid       LUID
	Attributes uint32
}

type TOKEN_PRIVILEGES struct {
	PrivilegeCount uint32
	Privileges     [1]LUID_AND_ATTRIBUTES
}

// enableShutdownPrivilege - SE_SHUTDOWN_NAME 권한 활성화
func enableShutdownPrivilege() error {
	var token windows.Token

	// 현재 프로세스 토큰 열기
	err := windows.OpenProcessToken(
		windows.CurrentProcess(),
		TOKEN_ADJUST_PRIVILEGES|TOKEN_QUERY,
		&token,
	)
	if err != nil {
		return fmt.Errorf("failed to open process token: %w", err)
	}
	defer token.Close()

	// SE_SHUTDOWN_NAME LUID 조회
	var luid LUID
	privilegeName, _ := syscall.UTF16PtrFromString("SeShutdownPrivilege")

	ret, _, err := procLookupPrivilegeValue.Call(
		0,
		uintptr(unsafe.Pointer(privilegeName)),
		uintptr(unsafe.Pointer(&luid)),
	)
	if ret == 0 {
		return fmt.Errorf("failed to lookup privilege: %w", err)
	}

	// 권한 활성화
	tp := TOKEN_PRIVILEGES{
		PrivilegeCount: 1,
		Privileges: [1]LUID_AND_ATTRIBUTES{
			{
				Luid:       luid,
				Attributes: SE_PRIVILEGE_ENABLED,
			},
		},
	}

	ret, _, err = procAdjustTokenPrivileges.Call(
		uintptr(token),
		0,
		uintptr(unsafe.Pointer(&tp)),
		0,
		0,
		0,
	)
	if ret == 0 {
		return fmt.Errorf("failed to adjust token privileges: %w", err)
	}

	return nil
}

// Shutdown - 시스템 종료
func Shutdown() error {
	if err := enableShutdownPrivilege(); err != nil {
		return err
	}

	ret, _, err := procExitWindowsEx.Call(
		uintptr(EWX_SHUTDOWN|EWX_FORCE),
		0,
	)
	if ret == 0 {
		return fmt.Errorf("failed to shutdown: %w", err)
	}

	return nil
}

// Reboot - 시스템 재부팅
func Reboot() error {
	if err := enableShutdownPrivilege(); err != nil {
		return err
	}

	ret, _, err := procExitWindowsEx.Call(
		uintptr(EWX_REBOOT|EWX_FORCE),
		0,
	)
	if ret == 0 {
		return fmt.Errorf("failed to reboot: %w", err)
	}

	return nil
}
