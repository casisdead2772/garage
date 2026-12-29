package workreports

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/privatefiles"
	"pasat/apps/api/internal/request"
)

const maxPhotoSize = 10 << 20

type Handler struct {
	service service
}

// NewHandler keeps photos in privateDir, which must not be served publicly.
// Without a recognizer the reports are filled in by hand.
func NewHandler(pool *pgxpool.Pool, currency, privateDir string, recognizer ReportRecognizer) *Handler {
	return &Handler{service: service{
		pool: pool, currency: currency, recognizer: recognizer,
		files: privatefiles.Store{Dir: filepath.Join(privateDir, "work-reports")},
	}}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	point := e.Group("/api/v1/service/points/:point_id/work-reports", requireAuth)
	point.GET("", h.List)
	point.POST("", h.Open)
	point.GET("/:id", h.Get)
	point.PUT("/:id", h.Save)
	point.DELETE("/:id", h.DeleteDraft)
	point.POST("/:id/send", h.Send)
	point.POST("/:id/share", h.Share)
	point.POST("/:id/photos", h.AddPhoto)
	point.GET("/:id/photos/:photo_id", h.GetPhoto)
	point.DELETE("/:id/photos/:photo_id", h.DeletePhoto)
	point.POST("/:id/photos/:photo_id/recognize", h.Recognize)

	e.GET("/api/v1/shared-work-report", h.GetShared)

	my := e.Group("/api/v1/my/work-reports", requireAuth)
	my.GET("", h.ListMine)
	my.POST("/claim", h.Claim)
	my.GET("/:id", h.GetMine)
	my.GET("/:id/photos/:photo_id", h.GetMyPhoto)
	my.POST("/:id/accept", h.Accept)
}

func (h *Handler) List(c echo.Context) error {
	return respond(c, http.StatusOK, func(ids []string) (any, error) {
		items, err := h.service.list(c.Request().Context(), userID(c), ids[0])
		return map[string]any{"items": items}, err
	}, "point_id")
}

func (h *Handler) Open(c echo.Context) error {
	var input createInput
	return respondTo(c, http.StatusCreated, &input, func(ids []string) (any, error) {
		return h.service.open(c.Request().Context(), userID(c), ids[0], input)
	}, "point_id")
}

func (h *Handler) Get(c echo.Context) error {
	return respond(c, http.StatusOK, func(ids []string) (any, error) {
		return h.service.get(c.Request().Context(), userID(c), ids[0], ids[1])
	}, "point_id", "id")
}

func (h *Handler) Save(c echo.Context) error {
	var input reportInput
	return respondTo(c, http.StatusOK, &input, func(ids []string) (any, error) {
		return h.service.save(c.Request().Context(), userID(c), ids[0], ids[1], input)
	}, "point_id", "id")
}

func (h *Handler) Send(c echo.Context) error {
	var input reportInput
	return respondTo(c, http.StatusOK, &input, func(ids []string) (any, error) {
		return h.service.send(c.Request().Context(), userID(c), ids[0], ids[1], input)
	}, "point_id", "id")
}

func (h *Handler) DeleteDraft(c echo.Context) error {
	return respond(c, http.StatusNoContent, func(ids []string) (any, error) {
		return nil, h.service.deleteDraft(c.Request().Context(), userID(c), ids[0], ids[1])
	}, "point_id", "id")
}

func (h *Handler) AddPhoto(c echo.Context) error {
	return respond(c, http.StatusCreated, func(ids []string) (any, error) {
		file, err := readUpload(c)
		if err != nil {
			return nil, err
		}
		return h.service.addPhoto(c.Request().Context(), userID(c), ids[0], ids[1], file)
	}, "point_id", "id")
}

func (h *Handler) DeletePhoto(c echo.Context) error {
	return respond(c, http.StatusNoContent, func(ids []string) (any, error) {
		return nil, h.service.deletePhoto(c.Request().Context(), userID(c), ids[0], ids[1], ids[2])
	}, "point_id", "id", "photo_id")
}

func (h *Handler) Recognize(c echo.Context) error {
	return respond(c, http.StatusOK, func(ids []string) (any, error) {
		return h.service.recognize(c.Request().Context(), userID(c), ids[0], ids[1], ids[2])
	}, "point_id", "id", "photo_id")
}

func (h *Handler) GetPhoto(c echo.Context) error {
	ids, err := uuidParams(c, "point_id", "id", "photo_id")
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	if err := requireMember(ctx, h.service.pool, ids[0], userID(c)); err != nil {
		return err
	}
	if _, err := loadPointReport(ctx, h.service.pool, ids[0], ids[1], false); err != nil {
		return err
	}
	return h.servePhoto(c, ids[1], ids[2])
}

func (h *Handler) ListMine(c echo.Context) error {
	return respond(c, http.StatusOK, func([]string) (any, error) {
		items, err := h.service.listMine(c.Request().Context(), userID(c))
		return map[string]any{"items": items}, err
	})
}

func (h *Handler) GetMine(c echo.Context) error {
	return respond(c, http.StatusOK, func(ids []string) (any, error) {
		return h.service.getMine(c.Request().Context(), userID(c), ids[0])
	}, "id")
}

func (h *Handler) GetMyPhoto(c echo.Context) error {
	ids, err := uuidParams(c, "id", "photo_id")
	if err != nil {
		return err
	}
	if _, err := loadReport(c.Request().Context(), h.service.pool, ` WHERE o.id = $2::uuid AND `+ownedByDriver, userID(c), ids[0]); err != nil {
		return err
	}
	return h.servePhoto(c, ids[0], ids[1])
}

func (h *Handler) Accept(c echo.Context) error {
	var input acceptInput
	return respondTo(c, http.StatusOK, &input, func(ids []string) (any, error) {
		return h.service.accept(c.Request().Context(), userID(c), ids[0], input)
	}, "id")
}

func (h *Handler) servePhoto(c echo.Context, reportID, photoID string) error {
	file, err := h.service.readPhoto(c.Request().Context(), reportID, photoID)
	if err != nil {
		return err
	}
	header := c.Response().Header()
	header.Set(echo.HeaderContentDisposition, mime.FormatMediaType("inline", map[string]string{"filename": file.Name}))
	header.Set(echo.HeaderXContentTypeOptions, "nosniff")
	header.Set(echo.HeaderCacheControl, "private, no-store")
	return c.Blob(http.StatusOK, file.ContentType, file.Data)
}

// readUpload streams the body, so that an oversized file is refused before it is read completely.
func readUpload(c echo.Context) (privatefiles.File, error) {
	req := c.Request()
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxPhotoSize+1<<20)
	reader, err := req.MultipartReader()
	if err != nil {
		return privatefiles.File{}, badRequest("multipart/form-data is required")
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		return privatefiles.File{}, badRequest("One file in the field \"file\" is required")
	}
	name := part.FileName()
	data, err := io.ReadAll(io.LimitReader(part, maxPhotoSize+1))
	if err != nil {
		return privatefiles.File{}, badRequest("Malformed multipart request")
	}
	if len(data) > maxPhotoSize {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusRequestEntityTooLarge, "The file must not exceed 10 MiB")
	}
	file, err := privatefiles.Prepare(name, data)
	if errors.Is(err, privatefiles.ErrUnsupported) {
		return privatefiles.File{}, echo.NewHTTPError(http.StatusUnsupportedMediaType, "The file must be a valid JPEG, PNG or PDF")
	}
	return file, err
}

func respondTo(c echo.Context, status int, input interface{ normalize() error }, act func(ids []string) (any, error), names ...string) error {
	return respond(c, status, func(ids []string) (any, error) {
		if err := request.JSON(c, input); err != nil {
			return nil, err
		}
		if err := input.normalize(); err != nil {
			return nil, err
		}
		return act(ids)
	}, names...)
}

// respond passes the UUIDs of the path to act in the order of the names.
func respond(c echo.Context, status int, act func(ids []string) (any, error), names ...string) error {
	ids, err := uuidParams(c, names...)
	if err != nil {
		return err
	}
	body, err := act(ids)
	if err != nil {
		return err
	}
	if status == http.StatusNoContent {
		return c.NoContent(status)
	}
	return c.JSON(status, body)
}

func uuidParams(c echo.Context, names ...string) ([]string, error) {
	ids := make([]string, 0, len(names))
	for _, name := range names {
		if !uuidPattern.MatchString(c.Param(name)) {
			return nil, badRequest(name + " must be a UUID")
		}
		ids = append(ids, c.Param(name))
	}
	return ids, nil
}

// userID is safe because every route is registered behind requireAuth.
func userID(c echo.Context) string { return auth.PrincipalFromContext(c).UserID }
