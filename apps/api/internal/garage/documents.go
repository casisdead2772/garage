package garage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

var documentKinds = []string{"insurance", "inspection", "registration", "other"}

type Document struct {
	ID        string       `json:"id"`
	VehicleID string       `json:"vehicle_id"`
	Kind      string       `json:"kind"`
	Title     string       `json:"title"`
	ExpiresOn *string      `json:"expires_on"`
	Notes     string       `json:"notes"`
	Files     []StoredFile `json:"files"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type documentInput struct {
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	ExpiresOn *string `json:"expires_on"`
	Notes     string  `json:"notes"`
}

func (input *documentInput) validate() error {
	input.Title = strings.TrimSpace(input.Title)
	input.Notes = strings.TrimSpace(input.Notes)
	if !slices.Contains(documentKinds, input.Kind) {
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown document kind")
	}
	if input.Kind == "other" && input.Title == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "A title is required for other documents")
	}
	if runeLen(input.Title) > 200 || runeLen(input.Notes) > 5000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Title or notes are too long")
	}
	if input.ExpiresOn != nil {
		if _, err := time.Parse(time.DateOnly, *input.ExpiresOn); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Expires on must be a date in YYYY-MM-DD format")
		}
	}
	return nil
}

type documentService struct {
	pool *pgxpool.Pool
}

func (h *Handler) CreateDocument(c echo.Context) error {
	return h.saveDocument(c, http.StatusCreated, h.documents.create)
}

func (h *Handler) UpdateDocument(c echo.Context) error {
	return h.saveDocument(c, http.StatusOK, h.documents.update)
}

func (h *Handler) saveDocument(c echo.Context, status int, save func(ctx context.Context, userID, id string, input documentInput) (Document, error)) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid id")
	}
	var input documentInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.validate(); err != nil {
		return err
	}
	document, err := save(c.Request().Context(), auth.PrincipalFromContext(c).UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(status, document)
}

func (s documentService) create(ctx context.Context, userID, vehicleID string, input documentInput) (Document, error) {
	var id string
	err := withTx(ctx, s.pool, "document creation", func(tx pgx.Tx) error {
		if err := lockOwnedVehicle(ctx, tx, userID, vehicleID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO garage_documents (vehicle_id, kind, title, expires_on, notes)
			VALUES ($1::uuid, $2, $3, $4::date, $5) RETURNING id::text
		`, vehicleID, input.Kind, input.Title, input.ExpiresOn, input.Notes).Scan(&id); err != nil {
			return fmt.Errorf("create document: %w", err)
		}
		return nil
	})
	if err != nil {
		return Document{}, err
	}
	return s.load(ctx, vehicleID, id)
}

func (s documentService) update(ctx context.Context, userID, documentID string, input documentInput) (Document, error) {
	var vehicleID string
	err := s.pool.QueryRow(ctx, `
		UPDATE garage_documents d
		SET kind = $3, title = $4, expires_on = $5::date, notes = $6, updated_at = now()
		FROM garage_vehicles v
		WHERE d.id = $1::uuid AND v.id = d.vehicle_id AND v.user_id = $2::uuid
			AND d.deleted_at IS NULL AND v.deleted_at IS NULL
		RETURNING d.vehicle_id::text
	`, documentID, userID, input.Kind, input.Title, input.ExpiresOn, input.Notes).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Document{}, echo.NewHTTPError(http.StatusNotFound, "Document not found")
	}
	if err != nil {
		return Document{}, fmt.Errorf("update document: %w", err)
	}
	return s.load(ctx, vehicleID, documentID)
}

func (s documentService) load(ctx context.Context, vehicleID, documentID string) (Document, error) {
	documents, err := loadDocuments(ctx, s.pool, vehicleID)
	if err != nil {
		return Document{}, err
	}
	index := slices.IndexFunc(documents, func(document Document) bool { return document.ID == documentID })
	if index < 0 {
		return Document{}, echo.NewHTTPError(http.StatusNotFound, "Document not found")
	}
	files, err := loadFiles(ctx, s.pool, vehicleID)
	if err != nil {
		return Document{}, err
	}
	documents[index].Files = files.of(documentID)
	return documents[index], nil
}

func loadDocuments(ctx context.Context, db querier, vehicleID string) ([]Document, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, vehicle_id::text, kind, title, expires_on, notes, created_at, updated_at
		FROM garage_documents
		WHERE vehicle_id = $1::uuid AND deleted_at IS NULL
		ORDER BY expires_on NULLS LAST, created_at, id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	documents, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Document, error) {
		document := Document{Files: []StoredFile{}}
		var expiresOn *time.Time
		err := row.Scan(&document.ID, &document.VehicleID, &document.Kind, &document.Title, &expiresOn,
			&document.Notes, &document.CreatedAt, &document.UpdatedAt)
		document.ExpiresOn = formatDate(expiresOn)
		return document, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan documents: %w", err)
	}
	return documents, nil
}
