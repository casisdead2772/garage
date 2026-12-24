package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/search"
)

const minPrefixLength = 3

// Words tells where each word occurs in the data of active services. A word that occurs only as
// the beginning of longer ones is marked as a prefix.
func (s *Store) Words(ctx context.Context, words []string) (map[string]search.Presence, error) {
	rows, err := s.pool.Query(ctx, `
		WITH asked AS (
			SELECT DISTINCT word, prefix, word || CASE WHEN prefix THEN ':*' ELSE '' END AS term
			FROM unnest($1::text[]) AS word, (VALUES (false), (true)) AS kinds(prefix)
			WHERE NOT prefix OR char_length(word) >= $2
		)
		SELECT word, prefix,
			EXISTS (SELECT 1 FROM auto_service_points WHERE is_active AND search_document @@ to_tsquery('russian', word || CASE WHEN prefix THEN ':*A' ELSE ':A' END)),
			EXISTS (SELECT 1 FROM auto_service_points WHERE is_active AND search_document @@ to_tsquery('russian', word || CASE WHEN prefix THEN ':*B' ELSE ':B' END)),
			EXISTS (SELECT 1 FROM auto_service_points WHERE is_active AND search_document @@ to_tsquery('russian', word || CASE WHEN prefix THEN ':*C' ELSE ':C' END))
				OR EXISTS (SELECT 1 FROM services WHERE is_active AND search_document @@ to_tsquery('russian', term))
		FROM asked
		ORDER BY prefix
	`, words, minPrefixLength)
	if err != nil {
		return nil, fmt.Errorf("look up search words: %w", err)
	}
	defer rows.Close()
	result := make(map[string]search.Presence, len(words))
	for rows.Next() {
		var word string
		var found search.Presence
		if err := rows.Scan(&word, &found.Prefix, &found.Name, &found.Address, &found.Other); err != nil {
			return nil, fmt.Errorf("scan search word: %w", err)
		}
		if _, known := result[word]; !known && (found.Name || found.Address || found.Other) {
			result[word] = found
		}
	}
	return result, rows.Err()
}

// SimilarWords finds the closest word among names and addresses for each misspelled one.
func (s *Store) SimilarWords(ctx context.Context, words []string) (map[string]string, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("begin similar words: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Lets the trigram index select candidates; the final threshold is below.
	if _, err := tx.Exec(ctx, `SET LOCAL pg_trgm.strict_word_similarity_threshold = 0.4`); err != nil {
		return nil, fmt.Errorf("set similarity threshold: %w", err)
	}
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT ON (asked.word) asked.word, candidate.word
		FROM unnest($1::text[]) AS asked(word)
		CROSS JOIN LATERAL (
			SELECT search_name || ' ' || search_address AS label
			FROM auto_service_points
			WHERE is_active AND (asked.word <<% search_name OR asked.word <<% search_address)
			LIMIT 200
		) points
		CROSS JOIN LATERAL regexp_split_to_table(points.label, ' ') AS candidate(word)
		WHERE char_length(candidate.word) >= 4 AND similarity(asked.word, candidate.word) >= 0.4
		ORDER BY asked.word, similarity(asked.word, candidate.word) DESC, candidate.word
	`, words)
	if err != nil {
		return nil, fmt.Errorf("find similar words: %w", err)
	}
	defer rows.Close()
	result := make(map[string]string)
	for rows.Next() {
		var word, similar string
		if err := rows.Scan(&word, &similar); err != nil {
			return nil, fmt.Errorf("scan similar word: %w", err)
		}
		result[word] = similar
	}
	return result, rows.Err()
}

// startsWords builds a condition that every typed word begins some word of the column.
func startsWords(column string, words []string, args *arguments) string {
	conditions := make([]string, 0, 2*len(words))
	for _, word := range words {
		placeholder := args.add(word)
		// The first condition can use the trigram index, the second one checks the beginning.
		conditions = append(conditions,
			column+" LIKE '%' || "+placeholder+" || '%'",
			"' ' || "+column+" LIKE '% ' || "+placeholder+" || '%'")
	}
	return strings.Join(conditions, " AND ")
}

func (s *Store) SuggestServices(ctx context.Context, words []string, limit int) ([]search.ServiceSuggestion, error) {
	args := &arguments{}
	condition := startsWords("search_name", words, args)
	first := args.add(strings.Join(words, " "))
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT id::text, COALESCE(NULLIF(name_ru, ''), name), COALESCE(NULLIF(address, ''), city), category
		FROM auto_service_points
		WHERE is_active AND %s
		ORDER BY search_name LIKE %s || '%%' DESC, verification_status = 'verified' DESC, name, id
		LIMIT %s
	`, condition, first, args.add(limit)), args.values...)
	if err != nil {
		return nil, fmt.Errorf("suggest services: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[search.ServiceSuggestion])
	if err != nil {
		return nil, fmt.Errorf("scan service suggestion: %w", err)
	}
	return items, nil
}

func (s *Store) SuggestStreets(ctx context.Context, words []string, limit int) ([]search.StreetSuggestion, error) {
	args := &arguments{}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT street, city
		FROM auto_service_points
		WHERE is_active AND COALESCE(street, '') <> '' AND %s
		GROUP BY street, city
		ORDER BY count(*) DESC, street, city
		LIMIT %s
	`, startsWords("search_address", words, args), args.add(limit)), args.values...)
	if err != nil {
		return nil, fmt.Errorf("suggest streets: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[search.StreetSuggestion])
	if err != nil {
		return nil, fmt.Errorf("scan street suggestion: %w", err)
	}
	return items, nil
}

func (s *Store) RecordSearch(ctx context.Context, properties map[string]any) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO analytics_events (event_name, properties) VALUES ('search', $1)`, properties)
	return err
}
