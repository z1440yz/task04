package logger

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func init() {
	Log = logrus.New()

	if err := os.MkdirAll("logs", 0755); err != nil {
		fmt.Printf("无法创建日志目录：%v\n", err)
		Log.SetOutput(os.Stdout)
		return
	}

	file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		Log.SetOutput(io.MultiWriter(os.Stdout, file))
	} else {
		Log.SetOutput(os.Stdout)
		fmt.Printf("WARN: 无法创建日志文件%v\n", err)
	}

	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: time.RFC3339,
	})

	Log.SetLevel(logrus.InfoLevel)
}

func Info(msg string, fields map[string]interface{}) {
	fields["level"] = "info"
	Log.WithFields(fields).Info(msg)
}

func Error(msg string, fields map[string]interface{}) {
	fields["level"] = "error"
	Log.WithFields(fields).Error(msg)
}

func Warn(msg string, fields map[string]interface{}) {
	fields["level"] = "warn"
	Log.WithFields(fields).Warn(msg)
}
