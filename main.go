package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type Config struct {
	Host           string
	Port           string
	Database       string
	User           string
	Password       string
	SSLMode        string
	Interval       string
	LogFile        string
	RequestTimeout string
}

func loadConfig() (Config, error) {
	godotenv.Load("config.env")

	cfg := Config{
		Host:           os.Getenv("DB_HOST"),
		Port:           os.Getenv("DB_PORT"),
		Database:       os.Getenv("DB_NAME"),
		User:           os.Getenv("DB_USER"),
		Password:       os.Getenv("DB_PASSWORD"),
		SSLMode:        os.Getenv("DB_SSLMODE"),
		Interval:       os.Getenv("PING_INTERVAL"),
		LogFile:        os.Getenv("LOG_FILE"),
		RequestTimeout: os.Getenv("REQUEST_TIMEOUT"),
	}

	return cfg, nil
}

func main() {
	cfg, _ := loadConfig()

	interval, _ := time.ParseDuration(cfg.Interval)
	timeoutDur, _ := time.ParseDuration(cfg.RequestTimeout)

	logFile, _ := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer logFile.Close()
	log.SetOutput(logFile)

	connStr := fmt.Sprintf("host=%s port=%s database=%s user=%s password=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Database, cfg.User, cfg.Password, cfg.SSLMode)

	var firstConnection bool = true

	for {
		db, err := sql.Open("pgx", connStr)
		if err != nil {
			msg := fmt.Sprintf("Ошибка подключения к базе данных: %v", err)
			fmt.Fprintln(os.Stderr, msg)
			log.Println(msg)
			time.Sleep(interval)
			continue
		} else {
			if firstConnection {
				msg := "Успешное подключение к базе данных"
				fmt.Fprintln(os.Stdout, msg)
				log.Println(msg)
				firstConnection = false
			}
		}

		func() {
			ctx, cancel := context.WithTimeout(context.Background(), timeoutDur)
			defer cancel()

			var version string
			err = db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					msg := fmt.Sprintf("Превышено время ожидания %s", cfg.RequestTimeout)
					fmt.Fprintln(os.Stderr, msg)
					log.Println(msg)
				} else {
					msg := fmt.Sprintf("Не удалось получить версию базы данных: %v", err)
					fmt.Fprintln(os.Stderr, msg)
					log.Println(msg)
				}
			} else {
				if !strings.Contains(strings.ToLower(version), "postgresql") {
					msg := fmt.Sprintf("Не типичный ответ на запрос версии базы данных: %s", version)
					fmt.Fprintln(os.Stdout, msg)
					log.Println(msg)
				} else {
					msg := fmt.Sprintf("Версия базы данных: %s", version)
					fmt.Fprintln(os.Stdout, msg)
					log.Println(msg)
				}
			}
		}()

		db.Close()
		time.Sleep(interval)
	}
}
