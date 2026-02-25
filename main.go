package main

import (
	"context"
	"errors"
	"github.com/XeRo174/go-url-shortener/internal/api"
	"github.com/XeRo174/go-url-shortener/internal/bootstrap"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	app := bootstrap.SetupApp()
	ginInstance := gin.New()
	ginInstance.Use(gin.Recovery())
	api.SetupRoute(ginInstance, app.Database, app.Environment.CodeLength, app.Environment.ServerAddress)
	srv := &http.Server{
		Addr:    app.Environment.ServerAddress,
		Handler: ginInstance,
	}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		logrus.Infof("Сервер запущен на '%s'", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	<-quit
	logrus.Infof("Получен сигнал завершения, начинаем graceful shutdown")
	ctx, cancel := context.WithTimeout(context.Background(), 60)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при завершении работы сервера: %v", err)
	}
	logrus.Infof("Сервер завершил обработку")
	if db, err := app.Database.DB(); err != nil {
		logrus.Errorf("Ошибка подключения к базе данных для закрытия: %v", err)
	} else if err := db.Close(); err != nil {
		logrus.Errorf("Ошибка закрытия базы данных: %v", err)
	}
	logrus.Infof("Соединение с базой данных закрыто")
	logrus.Infof("Соединение завершил работу")

}
