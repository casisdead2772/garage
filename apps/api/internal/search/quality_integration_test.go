package search_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/search"
	searchpostgres "pasat/apps/api/internal/search/postgres"
	"pasat/apps/api/internal/searchindex"
	"pasat/apps/api/internal/textmatch"
)

type qualityCase struct {
	Query   string    `json:"q"`
	Group   string    `json:"group"`
	Want    []int     `json:"want"`
	Only    bool      `json:"only"`
	First   []int     `json:"first"`
	Relaxed string    `json:"relaxed"`
	Options []string  `json:"options"`
	Near    []float64 `json:"near"`
	// Cause is a part of the explanation of a symptom. Without it no symptom may be recognised.
	Cause     string `json:"cause"`
	OpenToday bool   `json:"open_today"`
}

// newQualityService searches a temporary database that holds only the mock services, so rows left
// by other tests do not matter. The clock is fixed: Wednesday, 12:00 in Warsaw.
func newQualityService(t *testing.T) (*pgxpool.Pool, *search.Service) {
	t.Helper()
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run search quality scenarios")
	}
	pool := temporaryDatabase(t, databaseURL)
	service := search.NewService(searchpostgres.NewStore(pool), dictionary.New(pool))
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	service.SetClock(func() time.Time { return time.Date(2026, time.December, 23, 12, 0, 0, 0, warsaw) })
	return pool, service
}

// temporaryDatabase creates a database next to the test one, applies every migration and drops it after the test.
func temporaryDatabase(t *testing.T, databaseURL string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	server, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	name := fmt.Sprintf("search_test_%d", time.Now().UnixNano())
	if _, err := server.Exec(ctx, "CREATE DATABASE "+name+" TEMPLATE template0"); err != nil {
		t.Fatalf("create a temporary database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := server.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop the temporary database: %v", err)
		}
	})
	settings, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	settings.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	migrations, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range migrations {
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(path), err)
		}
	}
	pool.Reset() // connections opened before PostGIS existed do not know its types
	return pool
}

// loadMockServices runs the seed file of the mock services and returns the mock number of each service.
func loadMockServices(t *testing.T, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	ctx := context.Background()
	seed, err := os.ReadFile("../../seeds/10_services.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(seed)); err != nil {
		t.Fatalf("load mock services: %v", err)
	}
	if _, _, err := searchindex.Rebuild(ctx, pool); err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(ctx, `SELECT auto_service_point_id::text, external_id FROM auto_service_point_sources WHERE source = 'dev-mock'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	numbers := make(map[string]int)
	for rows.Next() {
		var id, external string
		if err := rows.Scan(&id, &external); err != nil {
			t.Fatal(err)
		}
		if numbers[id], err = strconv.Atoi(external); err != nil {
			t.Fatal(err)
		}
	}
	if len(numbers) != 24 {
		t.Fatalf("mock services = %d, want 24", len(numbers))
	}
	return numbers
}

// addFreeTime opens online booking for the given mock services. The value is the number of days
// until their first free time, counted from the fixed clock.
func addFreeTime(t *testing.T, pool *pgxpool.Pool, service *search.Service, numbers map[string]int, days map[int]int) {
	t.Helper()
	ctx := context.Background()
	var owner string
	if err := pool.QueryRow(ctx, `INSERT INTO users (phone) VALUES ('+48600999001') RETURNING id::text`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	for id, number := range numbers {
		if _, ok := days[number]; !ok {
			continue
		}
		if _, err := pool.Exec(ctx, `
			WITH point AS (
				UPDATE auto_service_points SET booking_mode = 'both' WHERE id = $1::uuid RETURNING id
			), member AS (
				INSERT INTO auto_service_point_memberships (auto_service_point_id, user_id, role) SELECT id, $2::uuid, 'owner' FROM point
			), resource AS (
				INSERT INTO booking_resources (auto_service_point_id, name, kind) SELECT id, 'Основной пост', 'post' FROM point RETURNING id
			)
			INSERT INTO schedules (booking_resource_id, weekday, opens_at, closes_at, time_zone, slot_duration_minutes)
			SELECT id, day, '09:00', '18:00', 'Europe/Warsaw', 60 FROM resource, generate_series(0, 6) day`, id, owner); err != nil {
			t.Fatal(err)
		}
	}
	service.WithFreeTime(func(_ context.Context, ids []string, _ int) (map[string]search.NearestTime, error) {
		result := make(map[string]search.NearestTime)
		for _, id := range ids {
			if offset, ok := days[numbers[id]]; ok {
				result[id] = search.NearestTime{StartsAt: time.Date(2026, time.December, 23+offset, 16, 0, 0, 0, time.UTC), TimeZone: "Europe/Warsaw"}
			}
		}
		return result, nil
	})
}

func searchWeights() search.Weights {
	weights := config.DefaultSearchWeights()
	return search.Weights{Name: weights.Name, VehicleMake: weights.VehicleMake, Work: weights.Work, Text: weights.Text, Quality: search.QualityWeights(config.DefaultSearchQuality())}
}

func TestSearchQuality(t *testing.T) {
	pool, service := newQualityService(t)
	numbers := loadMockServices(t, pool)
	// The oil change of 3 and the tyre fitting of 12 are free today, that of 15 only tomorrow. The
	// others are open but show no free time.
	addFreeTime(t, pool, service, numbers, map[int]int{3: 0, 12: 0, 15: 1})
	contents, err := os.ReadFile("testdata/queries.json")
	if err != nil {
		t.Fatal(err)
	}
	var set struct {
		Required      []qualityCase `json:"required"`
		PlannedPolish []string      `json:"planned_polish"`
	}
	if err := json.Unmarshal(contents, &set); err != nil {
		t.Fatal(err)
	}
	if len(set.Required) < 100 {
		t.Fatalf("the test set has %d queries, want at least 100", len(set.Required))
	}
	for _, test := range set.Required {
		t.Run(test.Group+"/"+test.Query, func(t *testing.T) {
			query := search.Query{Text: test.Query, Limit: 50, Weights: searchWeights()}
			if len(test.Near) == 3 {
				query.Radius = &search.RadiusFilter{Latitude: test.Near[0], Longitude: test.Near[1], RadiusMeters: test.Near[2]}
			}
			page, err := service.List(context.Background(), query)
			if err != nil {
				t.Fatal(err)
			}
			found := make([]int, 0, len(page.Items))
			for _, item := range page.Items {
				found = append(found, numbers[item.ID]) // 0 is a service that is not in the seed
			}
			if problem := test.check(found, page); problem != "" {
				understood, _ := json.Marshal(page.Interpretation)
				t.Errorf("%s\nfound %v\nunderstood %s", problem, found, understood)
			}
		})
	}
	t.Run("planned", func(t *testing.T) {
		t.Skipf("Polish is not supported yet: %s", strings.Join(set.PlannedPolish, ", "))
	})
}

func (c qualityCase) check(found []int, page search.Page) string {
	if len(c.First) > 0 && (len(found) == 0 || !slices.Contains(c.First, found[0])) {
		return fmt.Sprintf("the first result must be one of %v", c.First)
	}
	if c.Want != nil {
		if len(found) < len(c.Want) {
			return fmt.Sprintf("want first %v", c.Want)
		}
		head, want := slices.Clone(found[:len(c.Want)]), slices.Clone(c.Want)
		slices.Sort(head)
		slices.Sort(want)
		if !slices.Equal(head, want) {
			return fmt.Sprintf("want first %v", c.Want)
		}
	}
	if c.Only && len(found) != len(c.Want) {
		return fmt.Sprintf("want only %v", c.Want)
	}
	relaxed := ""
	if page.Relaxed != nil {
		relaxed = page.Relaxed.Type
	}
	if relaxed != c.Relaxed {
		return fmt.Sprintf("relaxed %q, want %q", relaxed, c.Relaxed)
	}
	if page.Interpretation.OpenToday != c.OpenToday {
		return fmt.Sprintf("open_today %v, want %v", page.Interpretation.OpenToday, c.OpenToday)
	}
	cause := ""
	for _, part := range page.Interpretation.Parts {
		cause += part.LikelyCause
	}
	if c.Cause == "" && cause != "" || !strings.Contains(cause, c.Cause) {
		return fmt.Sprintf("the symptom means %q, want %q", cause, c.Cause)
	}
	for _, slug := range c.Options {
		if len(page.Interpretation.Parts) != 1 || !slices.ContainsFunc(page.Interpretation.Parts[0].Options, func(option search.Option) bool { return option.Slug == slug }) {
			return fmt.Sprintf("the meaning %q is not offered", slug)
		}
	}
	return ""
}

// The migration has no way to normalize text, so it must list aliases already normalized.
func TestSeededAliasesAreNormalized(t *testing.T) {
	pool, _ := newQualityService(t)
	rows, err := pool.Query(context.Background(), `SELECT alias, normalized FROM tag_aliases`)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	var alias, stored string
	if _, err := pgx.ForEachRow(rows, []any{&alias, &stored}, func() error {
		count++
		if expected := textmatch.Normalize(alias); stored != expected {
			t.Errorf("alias %q is stored as %q, want %q", alias, stored, expected)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if count < 500 {
		t.Errorf("aliases = %d, want the whole reference list", count)
	}
}
