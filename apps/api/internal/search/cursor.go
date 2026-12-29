package search

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const CursorVersion = 5

// Cursor points at the last item of a page. It also fixes what must not change between pages:
// the moment used for "open now" and the condition that was dropped or replaced to get results.
type Cursor struct {
	Version        int     `json:"v"`
	FilterHash     string  `json:"f"`
	At             int64   `json:"t"`
	Dropped        int     `json:"x"`
	OpenToday      bool    `json:"o,omitempty"`
	Score          float64 `json:"s"`
	DistanceMeters float64 `json:"d"`
	ID             string  `json:"id"`
}

func (q Query) filterHash() (string, error) {
	type geoFilter struct {
		Latitude     float64 `json:"lat"`
		Longitude    float64 `json:"lng"`
		RadiusMeters float64 `json:"radius"`
	}
	var radius *geoFilter
	if q.Radius != nil {
		normalized := *q.Radius
		// Canonicalize negative zero so equivalent coordinates share a cursor hash.
		if normalized.Latitude == 0 {
			normalized.Latitude = 0
		}
		if normalized.Longitude == 0 {
			normalized.Longitude = 0
		}
		if normalized.RadiusMeters == 0 {
			normalized.RadiusMeters = 0
		}
		radius = &geoFilter{
			Latitude: normalized.Latitude, Longitude: normalized.Longitude, RadiusMeters: normalized.RadiusMeters,
		}
	}
	payload, err := json.Marshal(struct {
		Query             string     `json:"query"`
		Categories        []string   `json:"categories"`
		Tags              []string   `json:"tags"`
		Makes             []string   `json:"makes"`
		PriceCategory     string     `json:"price_category"`
		HasPhone          bool       `json:"has_phone"`
		HasWebsite        bool       `json:"has_website"`
		HasAddress        bool       `json:"has_address"`
		ExcludeDuplicates bool       `json:"exclude_duplicates"`
		OpenNow           bool       `json:"open_now"`
		Radius            *geoFilter `json:"radius"`
		CarMake           string     `json:"car_make"`
		Area              *Bounds    `json:"area"`
		FreeOn            string     `json:"free_on"`
		Bookable          bool       `json:"bookable"`
		IDs               []string   `json:"ids"`
		Sort              string     `json:"sort"`
	}{
		Query:             q.Text,
		Categories:        q.Categories,
		Tags:              q.Tags,
		Makes:             q.Makes,
		PriceCategory:     q.PriceCategory,
		HasPhone:          q.HasPhone,
		HasWebsite:        q.HasWebsite,
		HasAddress:        q.HasAddress,
		ExcludeDuplicates: q.ExcludeDuplicates,
		OpenNow:           q.OpenNow,
		Radius:            radius,
		CarMake:           q.CarMake,
		Area:              q.Area,
		FreeOn:            q.FreeOn,
		Bookable:          q.Bookable,
		IDs:               q.IDs,
		Sort:              q.Sort,
	})
	if err != nil {
		return "", fmt.Errorf("encode cursor filters: %w", err)
	}
	hash := sha256.Sum256(payload)
	return base64.RawURLEncoding.EncodeToString(hash[:]), nil
}

func decodeCursor(value string, filterHash string) (*Cursor, error) {
	if value == "" {
		return nil, nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("decode cursor: %w", err)
	}
	var cursor Cursor
	if err := json.Unmarshal(payload, &cursor); err != nil {
		return nil, fmt.Errorf("decode cursor payload: %w", err)
	}
	if cursor.Version != CursorVersion || cursor.FilterHash != filterHash || !isUUID(cursor.ID) ||
		math.IsNaN(cursor.Score) || math.IsInf(cursor.Score, 0) ||
		math.IsNaN(cursor.DistanceMeters) || math.IsInf(cursor.DistanceMeters, 0) ||
		cursor.At <= 0 || cursor.Dropped < -1 || cursor.Dropped >= maxTokens {
		return nil, fmt.Errorf("cursor is invalid or belongs to different filters")
	}
	return &cursor, nil
}

func EncodeCursor(cursor Cursor) (string, error) {
	payload, err := json.Marshal(cursor)
	if err != nil {
		return "", fmt.Errorf("encode cursor payload: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func isUUID(value string) bool {
	compact := strings.ReplaceAll(value, "-", "")
	if len(compact) != 32 {
		return false
	}
	if _, err := strconv.ParseUint(compact[:16], 16, 64); err != nil {
		return false
	}
	_, err := strconv.ParseUint(compact[16:], 16, 64)
	return err == nil
}
