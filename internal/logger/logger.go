package logger

import (
	"fmt"
	"log"
	"time"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	cyan   = "\033[36m"
	gray   = "\033[90m"
)

func timestamp() string {
	return gray + time.Now().Format("2006/01/02 15:04:05") + reset + " "
}

func Info(format string, args ...any) {
	log.SetFlags(0)
	log.Printf("%s%s%s%s", timestamp(), blue, fmt.Sprintf(format, args...), reset)
}

func Success(format string, args ...any) {
	log.SetFlags(0)
	log.Printf("%s%s%s%s", timestamp(), bold+green, fmt.Sprintf(format, args...), reset)
}

func Error(format string, args ...any) {
	log.SetFlags(0)
	log.Printf("%s%s%s%s", timestamp(), red, fmt.Sprintf(format, args...), reset)
}

func Fatal(format string, args ...any) {
	log.SetFlags(0)
	log.Fatalf("%s%s%s%s", timestamp(), bold+red, fmt.Sprintf(format, args...), reset)
}

func WorkerInfo(id int, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s%s[WORKER %d]%s %s\n", timestamp(), cyan, id, reset, msg)
}

func WorkerSuccess(id int, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s%s[WORKER %d]%s %s%s\n", timestamp(), green, id, reset, msg, reset)
}

func WorkerError(id int, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s%s[WORKER %d]%s %s%s%s\n", timestamp(), red, id, reset, red, msg, reset)
}

func WorkerDone(id int) {
	fmt.Printf("%s%s[WORKER %d]%s %sKanał zamknięty%s\n", timestamp(), yellow, id, reset, gray, reset)
}
