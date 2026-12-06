package utils

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

type Logger interface {
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
}

type stdLogger struct {
	json bool
	l    *log.Logger
}

type jsonLog struct {
	Level string `json:"level"`
	Time  string `json:"time"`
	Msg   string `json:"msg"`
}

func NewLogger(jsonMode bool) Logger {
	return &stdLogger{
		json: jsonMode,
		l:    log.New(os.Stdout, "", 0),
	}
}

func (s *stdLogger) Infof(format string, args ...any)  { s.write("INFO", format, args...) }
func (s *stdLogger) Warnf(format string, args ...any)  { s.write("WARN", format, args...) }
func (s *stdLogger) Errorf(format string, args ...any) { s.write("ERROR", format, args...) }

func (s *stdLogger) write(level, format string, args ...any) {
	msg := sprintf(format, args...)
	if !s.json {
		s.l.Printf("%s %s", level, msg)
		return
	}
	b, _ := json.Marshal(jsonLog{
		Level: level,
		Time:  time.Now().Format(time.RFC3339Nano),
		Msg:   msg,
	})
	s.l.Print(string(b))
}
