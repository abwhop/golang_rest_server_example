package app

import (
	"context"
	"email-send/configs"
	"email-send/internal/api"
	"email-send/internal/controller"
	"email-send/internal/repository"
	"email-send/internal/service"
	"email-send/pkg/middleware"
	"email-send/pkg/smtpemail"
	"errors"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

func Run(config *configs.Config) {
	lg := setupLogger()
	registry := prometheus.NewRegistry()

	dbLink, err := gorm.Open(postgres.Open(fmt.Sprintf("host=%s user=%s dbname=%s sslmode=disable password=%s", config.Database.Host, config.Database.Username, config.Database.Database, config.Database.Password)), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold:             config.Database.SlowThreshold, // Slow SQL threshold
				LogLevel:                  logger.Warn,                   // Log level
				IgnoreRecordNotFoundError: false,                         // Ignore ErrRecordNotFound error for logger
				ParameterizedQueries:      false,                         // Don't include params in the SQL log
				Colorful:                  true,                          // Disable color
			},
		),
	})
	if err != nil {
		lg.Fatal(err)
	}

	userRepository := repository.NewUserRepository(dbLink)

	mailSender := smtpemail.NewEmailSender(config.Smtp.SMTPHost, config.Smtp.SMTPPort, config.Smtp.Username, config.Smtp.Password)
	mailRepo := repository.NewEmailRepo(mailSender)
	systemRepo := repository.NewSystemsRepository()

	emailService := service.NewMailService(userRepository, mailRepo, systemRepo)

	emailController := controller.NewMailController(emailService, lg)

	authController := middleware.NewAuthController(config.Auth.Username, config.Auth.Password)
	loggerController := middleware.NewLoggerController(lg)

	srv := &http.Server{
		Addr:         ":" + config.HTTP.HttpPort,
		Handler:      api.SetupRouter(registry, authController, loggerController, emailController),
		ReadTimeout:  config.HTTP.ReadTimeout,
		WriteTimeout: config.HTTP.WriteTimeout,
		IdleTimeout:  config.HTTP.IdleTimeout,
	}

	lg.Printf("Run server in a goroutine on port: %s", config.HTTP.HttpPort)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			lg.Fatalf("Не получилось запустить сервер: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	lg.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		lg.Fatal("Server forced to shutdown:", err)
	}

	lg.Println("Server exiting")
}

func setupLogger() *logrus.Logger {
	var lg = logrus.New()
	lg.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339Nano,
		CallerPrettyfier: func(frame *runtime.Frame) (function string, file string) {
			fileName := path.Base(frame.File) + ":" + strconv.Itoa(frame.Line)
			return frame.Function, fileName
		},
	})
	lg.SetLevel(logrus.InfoLevel)
	return lg
}
