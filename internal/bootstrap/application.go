package bootstrap

import (
	"context"
	"github.com/XeRo174/go-url-shortener/internal/types"
	"github.com/joho/godotenv"
	"github.com/natefinch/lumberjack"
	"github.com/sethvargo/go-envconfig"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io"
	"os"
	"strings"
)

func SetupApp() *types.Application {
	application := types.Application{}
	_ = godotenv.Load()
	env := types.Environment{}
	ctx := context.Background()
	if err := envconfig.Process(ctx, &env); err != nil {
		logrus.Fatalf("Ошибка загрузки параметров env: %v", err)
	}
	application.Environment = env
	setupLogrus(env.LogFile)
	application.Database = connectToDB(env.DatabaseFile)
	return &application
}

func setupLogrus(logFile string) {
	TextFormatter := &logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "15:04:05 02-01-2006",
		DisableQuote:    true,
		PadLevelText:    true,
	}
	logWriter := &lumberjack.Logger{
		Filename:  logFile,
		Compress:  true,
		MaxSize:   1,
		LocalTime: true,
	}
	output := io.MultiWriter(logWriter, os.Stdout)
	logrus.SetFormatter(TextFormatter)
	logrus.SetOutput(output)
	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info(strings.Repeat("-", 10))
	logrus.Info("Сервер запущен")
	logrus.Info(strings.Repeat("-", 10))
}

func connectToDB(databaseFile string) *gorm.DB {
	var conn *gorm.DB
	var err error
	if conn, err = gorm.Open(sqlite.Open(databaseFile), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	}); err != nil {
		panic(err)
	}
	conn.AutoMigrate(&types.ShortUrlModel{})
	return conn
}
