package logging

import (
	"log"
	"os"
)

type Logger interface {
	Info(msg string)
	Error(msg string)
}

type logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
}

func NewLogger() Logger {
	return &logger{
		infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime),
		errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime),
	}
}

func (l *logger) Info(msg string) {
	l.infoLogger.Println(msg)
}

func (l *logger) Error(msg string) {
	l.errorLogger.Println(msg)
}