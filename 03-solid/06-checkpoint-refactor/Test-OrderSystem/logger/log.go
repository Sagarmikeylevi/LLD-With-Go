package logger

import "fmt"

type Log struct{}

func NewLog() *Log {
	return &Log{}
}

func (l Log) Log(message string) {
	fmt.Println("[LOG] ", message)
}
