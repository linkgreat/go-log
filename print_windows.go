package log

import (
	"fmt"
	"syscall"
)

var (
	kernel32    *syscall.LazyDLL  = syscall.NewLazyDLL(`kernel32.dll`)
	proc        *syscall.LazyProc = kernel32.NewProc(`SetConsoleTextAttribute`)
	CloseHandle *syscall.LazyProc = kernel32.NewProc(`CloseHandle`)

	// 给字体颜色对象赋值
	PrintColors = FontColor{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
)

type PrintColor int

func (pc PrintColor) Printf(temp string, args ...interface{}) {
	handle, _, _ := proc.Call(uintptr(syscall.Stdout), uintptr(pc))
	fmt.Printf(temp, args...)
	CloseHandle.Call(handle)
}

type FontColor struct {
	Black       PrintColor // 黑色
	Blue        PrintColor // 蓝色
	Green       PrintColor // 绿色
	Cyan        PrintColor // 青色
	Red         PrintColor // 红色
	Purple      PrintColor // 紫色
	Yellow      PrintColor // 黄色
	LightGray   PrintColor // 淡灰色（系统默认值）
	Gray        PrintColor // 灰色
	LightBlue   PrintColor // 亮蓝色
	LightGreen  PrintColor // 亮绿色
	LightCyan   PrintColor // 亮青色
	LightRed    PrintColor // 亮红色
	LightPurple PrintColor // 亮紫色
	LightYellow PrintColor // 亮黄色
	White       PrintColor // 白色
}
