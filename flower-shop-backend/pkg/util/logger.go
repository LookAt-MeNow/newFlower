package util

import (
	"flower-shop-backend/configs"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func InitLogger() error {
	Log = logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(configs.AppConfig.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	Log.SetLevel(level)

	// 设置输出格式
	if configs.AppConfig.Log.Format == "json" {
		Log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		Log.SetFormatter(&logrus.TextFormatter{})
	}

	// 设置输出
	if configs.AppConfig.Log.Output == "file" {
		logDir := "logs"
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return err
		}
		logFile := filepath.Join(logDir, "app.log")
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return err
		}
		Log.SetOutput(file)
	} else {
		Log.SetOutput(os.Stdout)
	}

	return nil
}
