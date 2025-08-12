package url

import (
	"context"
	"crypto/rand"
	"time"

	"git.github.com/awga0922/url-shortener/pkg/db"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type Manager struct {
	pool *pgxpool.Pool
}

func NewManager(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool}
}

func (m *Manager) insertShortUrl(ctx context.Context, url *urlRequest) (*shortUrlsRow, error) {

	urlQuery, args, err := m.insertShortUrlQuery(ctx, url)
	if err != nil {
		return nil, err
	}
	var result *shortUrlsRow
	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		row, err := txq.storeShortUrl(ctx, urlQuery, args)
		result = row
		return err
	}); err != nil {
		return nil, err
	}

	return result, nil
}
func (m *Manager) updateShortUrl(ctx context.Context, url *urlRequest, id string) (*shortUrlsRow, error) {

	urlQuery, args, err := m.updateShortUrlQuery(ctx, url, id)
	if err != nil {
		return nil, err
	}
	var result *shortUrlsRow
	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		row, err := txq.storeShortUrl(ctx, urlQuery, args)
		result = row
		return err
	}); err != nil {
		return nil, err
	}
	return result, nil
}
func (m *Manager) incrementAccessCount(ctx context.Context, id string) error {
	urlQuery, args, err := m.incrementAccessCountQuery(id)
	if err != nil {
		return  err
	}

	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		err := txq.incrementAccessCountQuery(ctx, urlQuery, args)
		return err
	}); err != nil {
		return err
	}
	return nil
}

func (m *Manager) getOriginalUrl(ctx context.Context, id string) (*shortUrlsRow, error) {

	urlQuery, args, err := m.getOriginalUrlQuery(id)
	if err != nil {
		return nil, err
	}
	var result *shortUrlsRow
	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		row, err := txq.fetchOriginalUrl(ctx, urlQuery, args)
		result = row
		return err
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func (m *Manager) getAccessCount(ctx context.Context, id string) (*shortUrlsRowStats, error) {

	urlQuery, args, err := m.getAccessCountQuery(id)
	if err != nil {
		return nil, err
	}
	var result *shortUrlsRowStats
	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		row, err := txq.getAccessCount(ctx, urlQuery, args)
		result = row
		return err
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func (m *Manager) deleteShortUrl(ctx context.Context, id string) error {
	urlQuery, args := m.deleteShortUrlQuery(id)

	if err := m.pool.BeginTxFunc(ctx, db.TxRW, func(tx pgx.Tx) error {
		txq := &TxQuery{tx}
		err := txq.deleteShortUrl(ctx, urlQuery, args)
		return err
	}); err != nil {
		return err
	}
	return nil
}

func (m Manager) insertShortUrlQuery(ctx context.Context, url *urlRequest) (string, []interface{}, error) {
	urlQuery := `WITH ins AS (
					INSERT INTO short_urls (url, shortCode, createdAt, updatedAt)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (url) DO NOTHING
					RETURNING id, url, shortCode, createdAt, updatedAt
				)
				SELECT * FROM ins
				UNION ALL
				SELECT id, url, shortCode, createdAt, updatedAt
				FROM short_urls
				WHERE url = $1
				LIMIT 1;`
	shortCode, err := GenerateUniqueShortCode(ctx, m.pool, 6)
	if err != nil {
		return "", nil, err
	}
	args := []interface{}{
		url.URL,
		shortCode,
		time.Now().UnixMilli(),
		time.Now().UnixMilli(),
	}
	return urlQuery, args, nil
}

func (m Manager) updateShortUrlQuery(ctx context.Context, url *urlRequest, id string) (string, []interface{}, error) {
	urlQuery := `UPDATE short_urls 
				SET url= $1,
					shortCode=$2,
					updatedAt=$3
				WHERE shortCode = $4
				RETURNING id, url, shortCode, createdAt, updatedAt;`
	shortCode, err := GenerateUniqueShortCode(ctx, m.pool, 6)
	if err != nil {
		return "", nil, err
	}
	args := []interface{}{
		url.URL,
		shortCode,
		time.Now().UnixMilli(),
		id,
	}
	return urlQuery, args, nil
}

func GenerateUniqueShortCode(ctx context.Context, db *pgxpool.Pool, length int) (string, error) {
	for {
		code, err := GenerateShortCode(length)
		if err != nil {
			return "", err
		}

		var exists bool
		err = db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM short_urls WHERE shortCode = $1)", code).Scan(&exists)
		if err != nil {
			return "", err
		}

		if !exists {
			return code, nil
		}
	}
}

func GenerateShortCode(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}

	return string(b), nil
}

func (m Manager) deleteShortUrlQuery(id string) (string, []interface{}) {
	urlQuery := `DELETE FROM short_urls WHERE shortcode = $1`

	args := []interface{}{
		id,
	}

	return urlQuery, args
}

func (m Manager) getOriginalUrlQuery(id string) (string, []interface{}, error) {
	urlQuery := `SELECT id, url, shortCode, createdAt, updatedAt
				FROM short_urls
				WHERE shortCode = $1
				RETURNING id, url, shortCode, createdAt, updatedAt;`
	args := []interface{}{
		id,
	}
	return urlQuery, args, nil
}

func (m Manager) getAccessCountQuery(id string) (string, []interface{}, error) {
	urlQuery := `SELECT id, url, shortCode, createdAt, updatedAt,accesscount FROM short_urls WHERE shortCode = $1;`
	args := []interface{}{
		id,
	}
	return urlQuery, args, nil
}

func (m Manager) incrementAccessCountQuery(id string) (string, []interface{}, error) {
	urlQuery := `UPDATE short_urls SET accessCount = accessCount + 1 WHERE shortCode = $1;`
	args := []interface{}{
		id,
	}
	return urlQuery, args, nil
}