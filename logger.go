package main

import (
	"fmt"
	"os"
	"time"
)

var logFile *os.File

func InitLogger() {
	logFile, _ = os.OpenFile(
		"output/scan_report.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
}

func Log(level, msg string) {
	line := fmt.Sprintf("[%s] %s | %s\n",
		level,
		time.Now().Format("2006-01-02 15:04:05"),
		msg,
	)
	fmt.Print(line)
	logFile.WriteString(line)
}
