package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func setupLocationTest(t *testing.T) (context.Context, string) {
	t.Helper()
	if _, err := db.NewTestDB("location_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	globals.DataDir = t.TempDir()
	u := &entity.UserORM{Username: sptr("alice"), Nickname: sptr("Alice"), PasswordHash: sptr("x")}
	if err := db.UserCreate(u); err != nil {
		t.Fatal(err)
	}
	return context.Background(), strconv.FormatUint(uint64(*u.Id), 10)
}

func locationTestInput(id string, lat, lng float64, at time.Time) *native.LocationPointInput {
	return &native.LocationPointInput{
		ClientPointId: sptr(id),
		DeviceId:      sptr("dev-1"),
		CapturedAt:    timestampOf(&at),
		LatWgs84:      &lat,
		LngWgs84:      &lng,
		AccuracyM:     f64ptr(12.0),
		Source:        sptr("movement"),
	}
}

func f64ptr(v float64) *float64 { return &v }

func TestWGS84ToGCJ02(t *testing.T) {
	lat, lng := wgs84ToGCJ02(39.9042, 116.4074)
	if math.Abs(lat-39.90560334316507) > 1e-6 || math.Abs(lng-116.41364225378803) > 1e-6 {
		t.Fatalf("got (%.10f, %.10f)", lat, lng)
	}
	// 中国境外不应偏移
	lat, lng = wgs84ToGCJ02(51.5074, -0.1278)
	if lat != 51.5074 || lng != -0.1278 {
		t.Fatalf("outside China got (%.7f, %.7f)", lat, lng)
	}
}

func TestLocationPointUploadIsIdempotentAndIsolated(t *testing.T) {
	ctx, alice := setupLocationTest(t)
	now := time.Now().UTC().Truncate(time.Second)
	in := locationTestInput("p-1", 39.9042, 116.4074, now)
	accepted, skipped, e := LocationPointUpload(ctx, alice, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{in}})
	if e != nil || accepted != 1 || skipped != 0 {
		t.Fatalf("first upload: accepted=%d skipped=%d err=%v", accepted, skipped, e)
	}
	// 同一 client_point_id 重传不增行
	accepted, skipped, e = LocationPointUpload(ctx, alice, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{in}})
	if e != nil || accepted != 0 || skipped != 1 {
		t.Fatalf("retry upload: accepted=%d skipped=%d err=%v", accepted, skipped, e)
	}
	list, total, e := LocationPointListView(ctx, alice, &native.LocationPointListReq{})
	if e != nil || total != 1 || len(list) != 1 {
		t.Fatalf("list: total=%d len=%d err=%v", total, len(list), e)
	}
	row := list[0]
	if row.GetClientPointId() != "p-1" || row.GetSource() != "movement" {
		t.Fatalf("unexpected point: %v", row)
	}
	if math.Abs(row.GetLatWgs84()-39.9042) > 1e-9 || math.Abs(row.GetLngWgs84()-116.4074) > 1e-9 {
		t.Fatalf("WGS84 not preserved: %v", row)
	}
	if math.Abs(row.GetLatGcj02()-39.90560334316507) > 1e-6 || math.Abs(row.GetLngGcj02()-116.41364225378803) > 1e-6 {
		t.Fatalf("GCJ02 not derived: %v", row)
	}

	// 另一个用户使用相同 client_point_id 不应被全局唯一约束挡住
	bobUser := &entity.UserORM{Username: sptr("bob"), Nickname: sptr("Bob"), PasswordHash: sptr("x")}
	if err := db.UserCreate(bobUser); err != nil {
		t.Fatal(err)
	}
	bob := strconv.FormatUint(uint64(*bobUser.Id), 10)
	accepted, _, e = LocationPointUpload(ctx, bob, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{in}})
	if e != nil || accepted != 1 {
		t.Fatalf("bob upload: accepted=%d err=%v", accepted, e)
	}
	if _, total, e := LocationPointListView(ctx, alice, &native.LocationPointListReq{}); e != nil || total != 1 {
		t.Fatalf("alice isolation: total=%d err=%v", total, e)
	}
}

func TestLocationPointListReturnsNewestFirst(t *testing.T) {
	ctx, user := setupLocationTest(t)
	older := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	newer := time.Now().UTC().Truncate(time.Second)
	_, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{
		locationTestInput("p-old", 39.9, 116.4, older),
		locationTestInput("p-new", 39.91, 116.41, newer),
	}})
	if e != nil {
		t.Fatal(e)
	}
	points, total, e := LocationPointListView(ctx, user, &native.LocationPointListReq{})
	if e != nil || total != 2 || len(points) != 2 {
		t.Fatalf("list: total=%d len=%d err=%v", total, len(points), e)
	}
	if points[0].GetClientPointId() != "p-new" || points[1].GetClientPointId() != "p-old" {
		t.Fatalf("unexpected order: %q, %q", points[0].GetClientPointId(), points[1].GetClientPointId())
	}
}

func TestAmapRequestErrorDoesNotLeakKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	baseURL := srv.URL
	srv.Close()
	_, err := amapReverseGeocode(context.Background(), baseURL, "secret-test-key", 39.9042, 116.4074)
	if err == nil {
		t.Fatal("expected request error")
	}
	if strings.Contains(err.Error(), "secret-test-key") {
		t.Fatalf("error leaked AMap key: %v", err)
	}
}

func TestLocationPointValidation(t *testing.T) {
	ctx, user := setupLocationTest(t)
	now := time.Now()
	bad := locationTestInput("p-bad", 91, 116, now)
	if _, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{bad}}); e == nil {
		t.Fatal("lat > 90 should be rejected")
	}
	bad = locationTestInput("", 39, 116, now)
	if _, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{bad}}); e == nil {
		t.Fatal("empty client id should be rejected")
	}
	many := make([]*native.LocationPointInput, maxLocationBatch+1)
	for i := range many {
		many[i] = locationTestInput(fmt.Sprintf("p-%d", i), 39, 116, now)
	}
	if _, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: many}); e == nil {
		t.Fatal("batch over limit should be rejected")
	}
}

func setupAmapTestConfig(t *testing.T, baseURL, key string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	body := fmt.Sprintf("amap:\n  web_service_key: %q\n  base_url: %q\n", key, baseURL)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	globals.ConfigPath = path
	config.Init()
	t.Cleanup(func() {
		reset := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(reset, []byte("amap:\n  web_service_key: \"\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		globals.ConfigPath = reset
		config.Init()
	})
}

func TestLocationPointGeocodeCachesAmapResult(t *testing.T) {
	ctx, user := setupLocationTest(t)
	now := time.Now().UTC().Truncate(time.Second)
	_, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{
		locationTestInput("p-geo", 39.9042, 116.4074, now),
	}})
	if e != nil {
		t.Fatal(e)
	}
	var mu sync.Mutex
	calls := 0
	var gotLocation string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/geocode/regeo" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		calls++
		gotLocation = r.URL.Query().Get("location")
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "1",
			"info":   "OK",
			"regeocode": map[string]any{
				"formatted_address": "北京市东城区某路",
			},
		})
	}))
	defer srv.Close()
	setupAmapTestConfig(t, srv.URL, "test-key")

	points, _, e := LocationPointListView(ctx, user, &native.LocationPointListReq{})
	if e != nil || len(points) != 1 {
		t.Fatalf("list: %v %v", points, e)
	}
	geo, e := LocationPointGeocode(ctx, user, &native.LocationPointGeocodeReq{Id: points[0].Id})
	if e != nil || geo.GetAddress() != "北京市东城区某路" || geo.GetAddressSource() != "amap" {
		t.Fatalf("geocode: %v %v", geo, e)
	}
	if geo.GetGeocodedAt() == nil {
		t.Fatal("missing geocoded_at")
	}
	ge, e := LocationPointGeocode(ctx, user, &native.LocationPointGeocodeReq{Id: points[0].Id})
	if e != nil || ge.GetAddress() != "北京市东城区某路" {
		t.Fatalf("cached geocode: %v %v", ge, e)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected 1 upstream call, got %d", calls)
	}
	if gotLocation != "116.413642,39.905603" {
		t.Fatalf("amap location = %q, want GCJ02", gotLocation)
	}
}

func TestLocationPointGeocodeRequiresKey(t *testing.T) {
	ctx, user := setupLocationTest(t)
	now := time.Now().UTC().Truncate(time.Second)
	_, _, e := LocationPointUpload(ctx, user, &native.LocationPointUploadReq{Points: []*native.LocationPointInput{
		locationTestInput("p-no-key", 39.9042, 116.4074, now),
	}})
	if e != nil {
		t.Fatal(e)
	}
	setupAmapTestConfig(t, "http://127.0.0.1:1", "")
	points, _, e := LocationPointListView(ctx, user, &native.LocationPointListReq{})
	if e != nil || len(points) != 1 {
		t.Fatal(e)
	}
	if _, e := LocationPointGeocode(ctx, user, &native.LocationPointGeocodeReq{Id: points[0].Id}); e == nil {
		t.Fatal("geocode should fail without key")
	}
}
