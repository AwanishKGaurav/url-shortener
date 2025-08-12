package db

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v4/pgxpool"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "admin"
	dbname   = "urls_db"
	tablename = "short_urls"
)
const (
	createTable = `
	CREATE TABLE IF NOT EXISTS short_urls (
		id        INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		url       TEXT NOT NULL,
		shortCode TEXT UNIQUE,
		createdAt BIGINT,
		updatedAt BIGINT,
		accessCount INT DEFAULT 0,
		UNIQUE(url)
	);`
)

type dbProvider struct{}

func NewDBProvider() *dbProvider {
	return &dbProvider{}
}

func (db *dbProvider) GetPGXPool() (*pgxpool.Pool, error) {
	connectionURI := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		user, password, host, port, dbname,
	)

	config, err := pgxpool.ParseConfig(connectionURI)
	if err != nil {
		return nil, fmt.Errorf("unable to parse pool config: %v", err)
	}

	pool, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %v", err)
	}

	return pool, nil
}

func (db *dbProvider) CreateDb(ctx context.Context) error {

	connectionURI := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/postgres",
		user, password, host, port,
	)

	config, err := pgxpool.ParseConfig(connectionURI)
	if err != nil {
		return fmt.Errorf("unable to parse pool config: %v", err)
	}

	pool, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("unable to create connection pool: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, fmt.Sprintf(`CREATE DATABASE "%s"`, dbname))
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			log.Printf("Database %s already exists", dbname)
		} else {
			return fmt.Errorf("failed to create database: %w", err)
		}
	}

	fmt.Printf("Database '%s' created successfully!\n", dbname)
	return nil
}

func (db *dbProvider) CreateURLShortenerTable(ctx context.Context,pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, createTable)
		if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			log.Printf("Table %s already exists", tablename)
		} else {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}
	return nil
}