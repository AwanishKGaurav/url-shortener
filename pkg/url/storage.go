package url

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2/log"
	"github.com/jackc/pgx/v4"
)

var ErrNotFound = errors.New("record not found")

type TxQuery struct {
	pgx.Tx
}

func (tx *TxQuery) storeShortUrl(ctx context.Context, urlQuery string, args []interface{}) (*shortUrlsRow, error) {
	var short shortUrlsRow

	err := tx.QueryRow(ctx, urlQuery, args...).Scan(
		&short.ID,
		&short.URL,
		&short.ShortCode,
		&short.CreatedAt,
		&short.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Error("Short URL not found, cause: %+v", err)
			return nil, ErrNotFound
		}
		log.Error("Failed to store short URL in transaction, cause: %+v", err)
		return nil, err
	}

	return &short, nil
}

func (tx *TxQuery) deleteShortUrl(ctx context.Context, urlQuery string, args []interface{}) error {

	tag, err := tx.Exec(ctx, urlQuery, args...)

	if tag.RowsAffected() == 0 {
		log.Error("No rows affected, short URL not found")
		return ErrNotFound
	}

	if err != nil {
		log.Error("Failed to delete short URL in transaction, cause: %+v", err)
		return err
	}
	return nil
}

func (tx *TxQuery) fetchOriginalUrl(ctx context.Context, urlQuery string, args []interface{}) (*shortUrlsRow, error) {

	var short shortUrlsRow

	err := tx.QueryRow(ctx, urlQuery, args...).Scan(
		&short.ID,
		&short.URL,
		&short.ShortCode,
		&short.CreatedAt,
		&short.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Error("Short URL not found, cause: %+v", err)
			return nil, ErrNotFound
		}
		log.Error("Failed to get Original URL, cause: %+v", err)
		return nil, err
	}

	return &short, nil
}


func (tx *TxQuery) getAccessCount(ctx context.Context, urlQuery string, args []interface{}) (*shortUrlsRowStats, error) {

	var short shortUrlsRowStats

	err := tx.QueryRow(ctx, urlQuery, args...).Scan(
		&short.ID,
		&short.URL,
		&short.ShortCode,
		&short.CreatedAt,
		&short.UpdatedAt,
		&short.AccessCount,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Error("Short URL not found, cause: %+v", err)
			return nil, ErrNotFound
		}
		log.Error("Failed to get Original URL, cause: %+v", err)
		return nil, err
	}

	return &short, nil
}

func (tx *TxQuery) incrementAccessCountQuery(ctx context.Context, urlQuery string, args []interface{}) error {
	tag, err := tx.Exec(ctx, urlQuery, args...)
		if tag.RowsAffected() == 0 {
		log.Error("No rows affected, short URL not found")
		return ErrNotFound
	}

	if err != nil {
		log.Error("Failed to update accesscount, cause: %+v", err)
		return err
	}
	return nil
}