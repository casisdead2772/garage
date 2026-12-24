package serviceprofile

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

type Handler struct {
	pool      *pgxpool.Pool
	uploadDir string
}

func NewHandler(pool *pgxpool.Pool, uploadDir string) *Handler {
	return &Handler{pool: pool, uploadDir: uploadDir}
}

func (h *Handler) service() *Service {
	return NewService(h.pool, h.uploadDir)
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/service/specialization-tags", h.ListSpecializationTags, requireAuth)
	e.GET("/api/v1/service/vehicle-makes", h.ListVehicleMakes, requireAuth)
	e.GET("/api/v1/service/points", h.ListPoints, requireAuth)
	e.POST("/api/v1/service/points", h.CreatePoint, requireAuth)
	e.POST("/api/v1/service/points/duplicates", h.FindDuplicates, requireAuth)
	e.GET("/api/v1/service/points/:id", h.GetPoint, requireAuth)
	e.PUT("/api/v1/service/points/:id/location", h.UpdateLocation, requireAuth)
	e.GET("/api/v1/service/points/:id/phones", h.ListPhones, requireAuth)
	e.POST("/api/v1/service/points/:id/phones", h.AddPhone, requireAuth)
	e.DELETE("/api/v1/service/points/:id/phones/:phone_id", h.RemovePhone, requireAuth)
	e.PATCH("/api/v1/service/points/:id", h.UpdatePoint, requireAuth)
	e.POST("/api/v1/service/points/:id/photo", h.UploadPointPhoto, requireAuth)
	e.GET("/uploads/:filename", h.ServeUpload)
	e.GET("/api/v1/service/points/:id/tags", h.ListPointTags, requireAuth)
	e.POST("/api/v1/service/points/:id/tags", h.RequestTag, requireAuth)

	admin := []echo.MiddlewareFunc{requireAuth, auth.RequireRoles("admin")}
	e.POST("/api/v1/admin/service-points", h.AdminCreatePoint, admin...)
	e.GET("/api/v1/admin/service-points/hidden", h.AdminListHiddenPoints, admin...)
	e.GET("/api/v1/admin/service-points/:id", h.AdminGetPoint, admin...)
	e.PATCH("/api/v1/admin/service-points/:id", h.AdminUpdatePoint, admin...)
	e.GET("/api/v1/admin/service-points/:id/phones", h.AdminListPhones, admin...)
	e.POST("/api/v1/admin/service-points/:id/phones", h.AdminAddPhone, admin...)
	e.DELETE("/api/v1/admin/service-points/:id/phones/:phone_id", h.AdminRemovePhone, admin...)
	e.POST("/api/v1/admin/service-points/:id/photo", h.AdminUploadPointPhoto, admin...)
	e.DELETE("/api/v1/admin/service-points/:id/photo", h.AdminRemovePointPhoto, admin...)
	e.GET("/api/v1/admin/service-points/:id/tags", h.AdminListPointTags, admin...)
	e.PATCH("/api/v1/admin/service-points/:id/tags", h.AdminChangePointTags, admin...)
	e.GET("/api/v1/admin/tag-requests", h.ListTagRequests, admin...)
	e.POST("/api/v1/admin/tag-requests/:point_id/:tag_id/approve", h.ApproveTagRequest, admin...)
	e.POST("/api/v1/admin/tag-requests/:point_id/:tag_id/reject", h.RejectTagRequest, admin...)
}
