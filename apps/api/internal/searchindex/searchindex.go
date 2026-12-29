// Package searchindex fills the columns that the search reads. Text is normalized here, in Go, the
// same way as a query, so whoever writes the texts of a card or an offer must call it.
package searchindex

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/textmatch"
)

const batchSize = 500

// Points updates the search columns of cards. Call it in the transaction that has inserted a card
// or changed its name, name_ru, brand, address, city or description, after the write.
func Points(ctx context.Context, tx pgx.Tx, pointIDs ...string) error {
	// The lock makes a concurrent change wait, so an older text cannot be written over a newer one.
	rows, err := tx.Query(ctx, `
		SELECT id::text, name, COALESCE(name_ru, ''), COALESCE(brand, ''),
			COALESCE(address, ''), city, COALESCE(description, '')
		FROM auto_service_points WHERE id = ANY($1::uuid[])
		ORDER BY id
		FOR NO KEY UPDATE
	`, pointIDs)
	if err != nil {
		return fmt.Errorf("read cards for the search: %w", err)
	}
	var ids, names, addresses, descriptions []string
	var id, name, nameRU, brand, address, city, description string
	if _, err := pgx.ForEachRow(rows, []any{&id, &name, &nameRU, &brand, &address, &city, &description}, func() error {
		ids = append(ids, id)
		names = append(names, normalize(name, nameRU, brand))
		addresses = append(addresses, normalize(address, city))
		descriptions = append(descriptions, normalize(description))
		return nil
	}); err != nil {
		return fmt.Errorf("scan cards for the search: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE auto_service_points s
		SET search_name = card.name, search_address = card.address, search_document = card.document
		FROM (
			SELECT id, name, address,
				setweight(to_tsvector('russian', name), 'A') || setweight(to_tsvector('russian', address), 'B')
					|| setweight(to_tsvector('russian', description), 'C') AS document
			FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[]) AS texts(id, name, address, description)
		) card
		WHERE s.id = card.id AND (s.search_name, s.search_address, s.search_document)
			IS DISTINCT FROM (card.name, card.address, card.document)
	`, ids, names, addresses, descriptions); err != nil {
		return fmt.Errorf("update cards for the search: %w", err)
	}
	return nil
}

// Offers updates the search column of service offers. Call it in the transaction that has inserted
// an offer or changed its name, after the write.
func Offers(ctx context.Context, tx pgx.Tx, offerIDs ...string) error {
	rows, err := tx.Query(ctx, `
		SELECT id::text, name FROM services WHERE id = ANY($1::uuid[]) ORDER BY id FOR NO KEY UPDATE
	`, offerIDs)
	if err != nil {
		return fmt.Errorf("read offers for the search: %w", err)
	}
	var ids, names []string
	var id, name string
	if _, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		ids = append(ids, id)
		names = append(names, normalize(name))
		return nil
	}); err != nil {
		return fmt.Errorf("scan offers for the search: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE services s SET search_document = to_tsvector('russian', offer.name)
		FROM unnest($1::uuid[], $2::text[]) AS offer(id, name)
		WHERE s.id = offer.id AND s.search_document IS DISTINCT FROM to_tsvector('russian', offer.name)
	`, ids, names); err != nil {
		return fmt.Errorf("update offers for the search: %w", err)
	}
	return nil
}

// Rebuild updates all cards and offers in small transactions and returns how many it went through.
func Rebuild(ctx context.Context, pool *pgxpool.Pool) (points, offers int, err error) {
	if points, err = rebuildTable(ctx, pool, "auto_service_points", Points); err != nil {
		return points, 0, err
	}
	offers, err = rebuildTable(ctx, pool, "services", Offers)
	return points, offers, err
}

func rebuildTable(ctx context.Context, pool *pgxpool.Pool, table string, update func(context.Context, pgx.Tx, ...string) error) (int, error) {
	total, last := 0, "00000000-0000-0000-0000-000000000000"
	for {
		var ids []string
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT id::text FROM `+table+` WHERE id > $1::uuid ORDER BY id LIMIT $2`, last, batchSize)
			if err != nil {
				return err
			}
			if ids, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil || len(ids) == 0 {
				return err
			}
			return update(ctx, tx, ids...)
		})
		if err != nil {
			return total, fmt.Errorf("rebuild search data of %s: %w", table, err)
		}
		if len(ids) == 0 {
			return total, nil
		}
		total += len(ids)
		last = ids[len(ids)-1]
	}
}

func normalize(texts ...string) string { return textmatch.Normalize(strings.Join(texts, " ")) }
