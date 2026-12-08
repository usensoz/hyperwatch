package main

import (
	"io"
	"os"
	"syscall"
	"unsafe"
)

var (
	console                    = syscall.NewLazyDLL("kernel32.dll")
	getConsoleMode             = console.NewProc("GetConsoleMode")
	getConsoleScreenBufferInfo = console.NewProc("GetConsoleScreenBufferInfo")
	fillConsoleOutputCharacter = console.NewProc("FillConsoleOutputCharacterW")
	fillConsoleOutputAttribute = console.NewProc("FillConsoleOutputAttribute")
	setConsoleCursorPosition   = console.NewProc("SetConsoleCursorPosition")
)

type consoleBuffer struct {
	Width, Height            int16
	CursorX, CursorY         int16
	Attributes               uint16
	Left, Top, Right, Bottom int16
	MaxWidth, MaxHeight      int16
}

func terminalRefresh(out io.Writer) func() {
	f, ok := out.(*os.File)
	if !ok {
		return nil
	}
	var mode uint32
	if ok, _, _ := getConsoleMode.Call(f.Fd(), uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return nil
	}
	return func() {
		var info consoleBuffer
		if ok, _, _ := getConsoleScreenBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info))); ok == 0 {
			return
		}
		rows := info.Bottom - info.Top + 1
		if info.Width <= 0 || rows <= 0 || info.Top < 0 {
			return
		}
		start := uintptr(uint32(uint16(info.Top)) << 16)
		length := uintptr(int(info.Width) * int(rows))
		var written uint32
		fillConsoleOutputCharacter.Call(f.Fd(), ' ', length, start, uintptr(unsafe.Pointer(&written)))
		fillConsoleOutputAttribute.Call(f.Fd(), uintptr(info.Attributes), length, start, uintptr(unsafe.Pointer(&written)))
		setConsoleCursorPosition.Call(f.Fd(), start)
	}
}
