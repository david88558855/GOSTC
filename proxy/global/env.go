package global

import (
	"fmt"
	"os"
	"path/filepath"
)

func Init() {
	// 模式
	if FLAG_DEV {
		MODE = "dev"
	} else {
		MODE = "prod"
	}
	if BASE_PATH != "" {
		// -p 指定的是应用运行目录本身，直接使用（相对路径转绝对路径）
		if abs, err := filepath.Abs(BASE_PATH); err == nil {
			BASE_PATH = abs
		}
	} else {
		if exe, err := os.Executable(); err == nil {
			BASE_PATH = filepath.Dir(exe)
		} else {
			BASE_PATH, _ = os.Getwd()
		}
	}
	LOGGER_FILE_PATH = BASE_PATH + "/data/gostc-proxy.log"

	fmt.Printf(`
========================================
MODE: %s
VERSION: %s
BASE_PATH: %s
LOGGER_FILE_PATH: %s
LOGGER_LEVEL: %s
========================================
`, MODE, VERSION, BASE_PATH, LOGGER_FILE_PATH, LOGGER_LEVEL)
}

var (
	VERSION   = "v2.1.2" // 版本
	BASE_PATH = ""       // 基础目录
	/*
		prod:生产模式，程序运行根路径和程序的所在目录保持一致
		dev:开发模式，程序运行根路径和pwd输出的目录保持一致
	*/
	FLAG_DEV         = true
	MODE             = "dev"
	LOGGER_FILE_PATH = ""     // 日志文件路径
	LOGGER_LEVEL     = "info" // 日志等级
)
