package garage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/privatefiles"
)

const (
	maxFileSize       = 10 << 20
	maxFilesPerParent = 10
)

// StoredFile describes an attachment; its content is served only to the owner.
type StoredFile struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
}

// FileParent is what a file is attached to. The values are column names of garage_files.
type FileParent string

const (
	EntryFile    FileParent = "entry_id"
	FuelFile     FileParent = "fuel_entry_id"
	DocumentFile FileParent = "document_id"
)

var fileParentTables = map[FileParent]string{
	EntryFile:    "garage_maintenance_entries",
	FuelFile:     "garage_fuel_entries",
	DocumentFile: "garage_documents",
}

type fileService struct {
	pool  *pgxpool.Pool
	store privatefiles.Store
}

type vehicleFiles map[string][]StoredFile

func (files vehicleFiles) of(parentID string) []StoredFile {
	if items := files[parentID]; items != nil {
		return items
	}
	return []StoredFile{}
}

// FileStore keeps garage files apart from other private documents.
func FileStore(privateDir string) privatefiles.Store {
	return privatefiles.Store{Dir: filepath.Join(privateDir, "garage")}
}

// AttachFile saves the file to the store and adds it to a record inside the
// caller's transaction. When the transaction fails later, the caller removes
// the returned key from the store; a forgotten one is removed after a day.
func AttachFile(ctx context.Context, tx pgx.Tx, store privatefiles.Store, userID string, parent FileParent, parentID string, file privatefiles.File) (StoredFile, string, error) {
	table, ok := fileParentTables[parent]
	if !ok {
		return StoredFile{}, "", fmt.Errorf("unknown file parent %q", parent)
	}
	var vehicleID string
	err := tx.QueryRow(ctx, `
		SELECT p.vehicle_id::text
		FROM `+table+` p JOIN garage_vehicles v ON v.id = p.vehicle_id
		WHERE p.id = $1::uuid AND v.user_id = $2::uuid AND p.deleted_at IS NULL AND v.deleted_at IS NULL
		FOR UPDATE OF p
	`, parentID, userID).Scan(&vehicleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StoredFile{}, "", echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}
	if err != nil {
		return StoredFile{}, "", fmt.Errorf("lock file parent: %w", err)
	}
	var count int
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM garage_files WHERE `+string(parent)+` = $1::uuid AND deleted_at IS NULL
	`, parentID).Scan(&count); err != nil {
		return StoredFile{}, "", fmt.Errorf("count files: %w", err)
	}
	if count >= maxFilesPerParent {
		return StoredFile{}, "", echo.NewHTTPError(http.StatusConflict, "At most 10 files are allowed")
	}
	key, err := store.Save(file.Data)
	if err != nil {
		return StoredFile{}, "", err
	}
	stored := StoredFile{Name: file.Name, ContentType: file.ContentType, SizeBytes: int64(len(file.Data))}
	if err := tx.QueryRow(ctx, `
		INSERT INTO garage_files (vehicle_id, `+string(parent)+`, storage_key, name, content_type, size_bytes)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6) RETURNING id::text, created_at
	`, vehicleID, parentID, key, stored.Name, stored.ContentType, stored.SizeBytes).Scan(&stored.ID, &stored.CreatedAt); err != nil {
		return StoredFile{}, "", errors.Join(fmt.Errorf("create file record: %w", err), store.Remove(key))
	}
	return stored, key, nil
}

func (h *Handler) UploadFile(parent FileParent) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !uuidPattern.MatchString(c.Param("id")) {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid id")
		}
		file, err := readUpload(c)
		if err != nil {
			return err
		}
		stored, err := h.files.create(c.Request().Context(), auth.PrincipalFromContext(c).UserID, parent, c.Param("id"), file)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, stored)
	}
}

// readUpload streams the body, so that an oversized file is refused before it is read completely.
func readUpload(c echo.Context) (privatefiles.File, error) {
	req := c.Request()
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxFileSize+1<<20)
	reader, err := req.MultipartReader()
	if err != nil {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusBadRequest, "multipart/form-data is required")
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusBadRequest, "One file in the field \"file\" is required")
	}
	data, err := io.ReadAll(io.LimitReader(part, maxFileSize+1))
	if err != nil {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusBadRequest, "Malformed multipart request")
	}
	if len(data) > maxFileSize {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "The file must not exceed 10 MiB")
	}
	name := part.FileName()
	if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusBadRequest, "Send one file at a time")
	}
	file, err := privatefiles.Prepare(name, data)
	if errors.Is(err, privatefiles.ErrUnsupported) {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusUnsupportedMediaType, "The file must be a valid JPEG, PNG or PDF")
	}
	return file, err
}

func (s fileService) create(ctx context.Context, userID string, parent FileParent, parentID string, file privatefiles.File) (StoredFile, error) {
	var stored StoredFile
	var key string
	err := withTx(ctx, s.pool, "file upload", func(tx pgx.Tx) error {
		var err error
		stored, key, err = AttachFile(ctx, tx, s.store, userID, parent, parentID, file)
		return err
	})
	if err != nil && key != "" {
		err = errors.Join(err, s.store.Remove(key))
	}
	return stored, err
}

func (h *Handler) DownloadFile(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid file id")
	}
	var file StoredFile
	var key string
	// Files of deleted records and cars are hidden too.
	err := h.files.pool.QueryRow(c.Request().Context(), `
		SELECT f.name, f.content_type, f.storage_key
		FROM garage_files f
		JOIN garage_vehicles v ON v.id = f.vehicle_id
		LEFT JOIN garage_maintenance_entries e ON e.id = f.entry_id
		LEFT JOIN garage_fuel_entries u ON u.id = f.fuel_entry_id
		LEFT JOIN garage_documents d ON d.id = f.document_id
		WHERE f.id = $1::uuid AND v.user_id = $2::uuid
			AND num_nonnulls(f.deleted_at, v.deleted_at, e.deleted_at, u.deleted_at, d.deleted_at) = 0
	`, c.Param("id"), auth.PrincipalFromContext(c).UserID).Scan(&file.Name, &file.ContentType, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "File not found")
	}
	if err != nil {
		return fmt.Errorf("load file: %w", err)
	}
	data, err := h.files.store.Read(key)
	if err != nil {
		return fmt.Errorf("read private file: %w", err)
	}
	header := c.Response().Header()
	header.Set(echo.HeaderContentDisposition, mime.FormatMediaType("inline", map[string]string{"filename": file.Name}))
	header.Set(echo.HeaderXContentTypeOptions, "nosniff")
	header.Set(echo.HeaderCacheControl, "private, no-store")
	return c.Blob(http.StatusOK, file.ContentType, data)
}

func loadFiles(ctx context.Context, db querier, vehicleID string) (vehicleFiles, error) {
	rows, err := db.Query(ctx, `
		SELECT COALESCE(entry_id, fuel_entry_id, document_id)::text, id::text, name, content_type, size_bytes, created_at
		FROM garage_files WHERE vehicle_id = $1::uuid AND deleted_at IS NULL
		ORDER BY created_at, id
	`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	defer rows.Close()
	files := vehicleFiles{}
	for rows.Next() {
		var parentID string
		var file StoredFile
		if err := rows.Scan(&parentID, &file.ID, &file.Name, &file.ContentType, &file.SizeBytes, &file.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan file: %w", err)
		}
		files[parentID] = append(files[parentID], file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate files: %w", err)
	}
	return files, nil
}
