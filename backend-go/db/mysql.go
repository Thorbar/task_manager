package db

import (
	"context"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	"net"
	"task-manager/backend-go/config"
	"time"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	dsn := mysql.NewConfig()
	dsn.User, dsn.Passwd, dsn.DBName = cfg.DBUser, cfg.DBPassword, cfg.DBName
	dsn.Net, dsn.Addr = "tcp", net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	dsn.ParseTime = true
	dsn.ClientFoundRows = true // An unchanged UPDATE still matches an owned row.
	dsn.Timeout, dsn.ReadTimeout, dsn.WriteTimeout = 5*time.Second, 10*time.Second, 10*time.Second
	store, err := sql.Open("mysql", dsn.FormatDSN())
	if err != nil {
		return nil, err
	}
	store.SetMaxOpenConns(20)
	store.SetMaxIdleConns(5)
	store.SetConnMaxLifetime(3 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := store.PingContext(ctx); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}
