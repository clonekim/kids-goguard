package windowsapi

import (
	"fmt"
	"syscall"
	"unsafe"
	"window-monitor/internal/models"

	"golang.org/x/sys/windows"
)

const (
	PROCESS_QUERY_INFORMATION = 0x0400
	PROCESS_VM_READ           = 0x0010
)

var (
	psapi                    = syscall.NewLazyDLL("psapi.dll")
	procEnumProcesses        = psapi.NewProc("EnumProcesses")
	procGetModuleBaseNameW   = psapi.NewProc("GetModuleBaseNameW")
	procGetModuleFileNameExW = psapi.NewProc("GetModuleFileNameExW")
)

// GetRunningProcesses - 실행 중인 프로세스 목록
func GetRunningProcesses() ([]models.ProcessInfo, error) {
	var processes []models.ProcessInfo
	var pids [2048]uint32
	var bytesReturned uint32

	ret, _, err := procEnumProcesses.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)*4),
		uintptr(unsafe.Pointer(&bytesReturned)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("failed to enum processes: %w", err)
	}

	count := int(bytesReturned) / 4

	for i := 0; i < count; i++ {
		pid := pids[i]
		if pid == 0 {
			continue
		}

		if info, err := getProcessInfo(pid); err == nil {
			processes = append(processes, info)
		}
	}

	return processes, nil
}

// getProcessInfo - 프로세스 정보 조회
func getProcessInfo(pid uint32) (models.ProcessInfo, error) {
	handle, err := windows.OpenProcess(
		PROCESS_QUERY_INFORMATION|PROCESS_VM_READ,
		false,
		pid,
	)
	if err != nil {
		return models.ProcessInfo{}, err
	}
	defer windows.CloseHandle(handle)

	var nameBuffer [260]uint16
	var pathBuffer [260]uint16

	// 프로세스 이름
	ret, _, _ := procGetModuleBaseNameW.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&nameBuffer[0])),
		uintptr(len(nameBuffer)),
	)

	// 프로세스 경로
	ret2, _, _ := procGetModuleFileNameExW.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&pathBuffer[0])),
		uintptr(len(pathBuffer)),
	)

	name := ""
	path := ""

	if ret > 0 {
		name = syscall.UTF16ToString(nameBuffer[:ret])
	}
	if ret2 > 0 {
		path = syscall.UTF16ToString(pathBuffer[:ret2])
	}

	return models.ProcessInfo{
		PID:  pid,
		Name: name,
		Path: path,
	}, nil
}
