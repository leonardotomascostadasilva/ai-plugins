package main

import (
	"syscall"
	"unsafe"
)

const (
	moveFileReplaceExisting = 0x1
	moveFileWriteThrough    = 0x8
)

var moveFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

func replaceFile(source, target string) error {
	sourcePath, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}

	targetPath, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}

	result, _, err := moveFileEx.Call(
		uintptr(unsafe.Pointer(sourcePath)),
		uintptr(unsafe.Pointer(targetPath)),
		moveFileReplaceExisting|moveFileWriteThrough,
	)
	if result == 0 {
		return err
	}
	return nil
}
