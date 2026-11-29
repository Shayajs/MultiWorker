//go:build windows

package main

import "golang.org/x/sys/windows"

var instanceMutex windows.Handle

func lockInstance() bool {
	name, err := windows.UTF16PtrFromString("Local\\MultiWorkerMC")
	if err != nil {
		return true
	}
	handle, err := windows.CreateMutex(nil, true, name)
	if err != nil {
		return true
	}
	status, _ := windows.WaitForSingleObject(handle, 0)
	if status == uint32(windows.WAIT_TIMEOUT) {
		windows.CloseHandle(handle)
		return false
	}
	instanceMutex = handle
	return true
}
