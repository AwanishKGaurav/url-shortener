package db

import "github.com/jackc/pgx/v4"

var (
	TxRO = pgx.TxOptions{
		AccessMode: pgx.ReadOnly,
	}
	TxRW = pgx.TxOptions{
		AccessMode: pgx.ReadWrite,
	}
)