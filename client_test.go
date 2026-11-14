package anandfactory

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(srv.URL, "test-token"), srv
}

func TestNew(t *testing.T) {
	c := New("https://example.com/", "tok123")
	if c.baseURL != "https://example.com" {
		t.Errorf("baseURL = %q, want trailing slash stripped", c.baseURL)
	}
	if c.token != "tok123" {
		t.Errorf("token = %q", c.token)
	}
}

func TestWithTimeout(t *testing.T) {
	c := New("https://example.com", "tok")
	c.WithTimeout(5 * time.Second)
	if c.httpClient.Timeout != 5*time.Second {
		t.Errorf("timeout = %v", c.httpClient.Timeout)
	}
}

func TestAuthHeader(t *testing.T) {
	var gotAuth string
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte("[]"))
	})
	c.ListProducts(context.Background())
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization = %q", gotAuth)
	}
}

func TestAPIError(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{"error": "product not found"})
	})
	_, err := c.GetProduct(context.Background(), "abc")
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("IsNotFound = false for %v", err)
	}
	if !strings.Contains(err.Error(), "product not found") {
		t.Errorf("error = %q", err.Error())
	}
}

func TestForbidden(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]string{"error": "no access"})
	})
	_, err := c.ListProducts(context.Background())
	if !IsForbidden(err) {
		t.Errorf("IsForbidden = false for %v", err)
	}
}

func TestRetryOn500(t *testing.T) {
	attempts := 0
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(500)
			w.Write([]byte(`{"error":"internal"}`))
			return
		}
		w.Write([]byte(`[]`))
	})
	products, err := c.ListProducts(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(products) != 0 {
		t.Errorf("got %d products", len(products))
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestListProducts(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/products" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode([]Product{
			{ID: "p1", Name: "Omi CV1"},
			{ID: "p2", Name: "Omi CV2"},
		})
	})
	products, err := c.ListProducts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 2 {
		t.Fatalf("got %d products", len(products))
	}
	if products[0].Name != "Omi CV1" {
		t.Errorf("name = %q", products[0].Name)
	}
}

func TestGetProduct(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/products/p1") {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ProductDetail{
			Product:       &Product{ID: "p1", Name: "Omi"},
			RevisionCount: 3,
			StationCount:  2,
		})
	})
	detail, err := c.GetProduct(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Product.Name != "Omi" {
		t.Errorf("name = %q", detail.Product.Name)
	}
	if detail.RevisionCount != 3 {
		t.Errorf("revision_count = %d", detail.RevisionCount)
	}
}

func TestCreateProduct(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method = %s", r.Method)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["name"] != "New Product" {
			t.Errorf("name = %q", body["name"])
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(Product{ID: "new-id", Name: "New Product"})
	})
	p, err := c.CreateProduct(context.Background(), "New Product")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "new-id" {
		t.Errorf("id = %q", p.ID)
	}
}

func TestListStations(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]Station{
			{ID: "s1", Location: "Factory A"},
		})
	})
	stations, err := c.ListStations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(stations) != 1 || stations[0].Location != "Factory A" {
		t.Errorf("stations = %+v", stations)
	}
}

func TestListReleases(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/programs/prog1/releases") {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode([]Release{
			{ID: "r1", Version: "v1.0.0", Status: "published"},
		})
	})
	releases, err := c.ListReleases(context.Background(), "prog1")
	if err != nil {
		t.Fatal(err)
	}
	if len(releases) != 1 || releases[0].Version != "v1.0.0" {
		t.Errorf("releases = %+v", releases)
	}
}

func TestLatestRelease(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/releases/latest") {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Release{ID: "r2", Version: "v2.0.0", Status: "published"})
	})
	rel, err := c.LatestRelease(context.Background(), "prog1")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "v2.0.0" {
		t.Errorf("version = %q", rel.Version)
	}
}

func TestPublishRelease(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" {
			t.Errorf("method = %s", r.Method)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["status"] != "published" {
			t.Errorf("status = %q", body["status"])
		}
		json.NewEncoder(w).Encode(Release{ID: "r1", Status: "published"})
	})
	rel, err := c.PublishRelease(context.Background(), "r1")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Status != "published" {
		t.Errorf("status = %q", rel.Status)
	}
}

func TestListDevices(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("product"); q != "prod1" {
			t.Errorf("product query = %q", q)
		}
		json.NewEncoder(w).Encode([]Device{
			{ID: "d1", Serial: "OMI-001"},
		})
	})
	devices, err := c.ListDevices(context.Background(), "prod1")
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Serial != "OMI-001" {
		t.Errorf("devices = %+v", devices)
	}
}

func TestLookupDevice(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("serial") != "OMI-001" {
			t.Errorf("serial = %q", r.URL.Query().Get("serial"))
		}
		json.NewEncoder(w).Encode(Device{ID: "d1", Serial: "OMI-001"})
	})
	dev, err := c.LookupDevice(context.Background(), DeviceLookupParams{Serial: "OMI-001"})
	if err != nil {
		t.Fatal(err)
	}
	if dev.Serial != "OMI-001" {
		t.Errorf("serial = %q", dev.Serial)
	}
}

func TestDownloadToFile(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="firmware.bin"`)
		w.Write([]byte("binary-data"))
	})
	dest := filepath.Join(t.TempDir(), "dl.bin")
	err := c.DownloadStationBinary(context.Background(), "s1", "linux-amd64", dest)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary-data" {
		t.Errorf("data = %q", data)
	}
}

func TestUploadRun(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method = %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/stations/s1/runs") {
			t.Errorf("path = %s", r.URL.Path)
		}
		ct := r.Header.Get("Content-Type")
		if !strings.Contains(ct, "multipart") {
			t.Errorf("content-type = %s", ct)
		}
		r.ParseMultipartForm(10 << 20)
		if _, _, err := r.FormFile("manifest"); err != nil {
			t.Errorf("no manifest file: %v", err)
		}
		json.NewEncoder(w).Encode(TestRun{RunID: "run-1", Verdict: "PASS"})
	})

	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	os.WriteFile(manifestPath, []byte(`{"version":"2.0"}`), 0644)

	run, err := c.UploadRun(context.Background(), "s1", manifestPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if run.Verdict != "PASS" {
		t.Errorf("verdict = %q", run.Verdict)
	}
}

func TestWhoAmI(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/me" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Identity{
			TokenType: "org",
			OrgName:   "Based Hardware",
		})
	})
	id, err := c.WhoAmI(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id.OrgName != "Based Hardware" {
		t.Errorf("org = %q", id.OrgName)
	}
}

func TestGetStats(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Stats{
			Stations: 5,
			TestRuns: 100,
			Passed:   90,
			Failed:   10,
		})
	})
	stats, err := c.GetStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Stations != 5 || stats.TestRuns != 100 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestDeleteProduct(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("method = %s", r.Method)
		}
		w.WriteHeader(200)
		w.Write([]byte(`{"ok":true}`))
	})
	err := c.DeleteProduct(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestContextCancellation(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.Write([]byte("[]"))
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := c.ListProducts(ctx)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestBuildStation(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method = %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/build/linux-amd64") {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`{"status":"building"}`))
	})
	resp, err := c.BuildStation(context.Background(), "s1", "linux-amd64")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(resp), "building") {
		t.Errorf("resp = %s", resp)
	}
}

func TestListPatches(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]RevisionPatch{
			{ID: "patch1", Subject: "Fix BOM", Status: "draft"},
		})
	})
	patches, err := c.ListPatches(context.Background(), "rev1")
	if err != nil {
		t.Fatal(err)
	}
	if len(patches) != 1 || patches[0].Subject != "Fix BOM" {
		t.Errorf("patches = %+v", patches)
	}
}

func TestListRoles(t *testing.T) {
	c, _ := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]Role{
			{ID: "role_product_admin", Name: "Product Admin"},
			{ID: "role_manufacturer", Name: "Manufacturer"},
		})
	})
	roles, err := c.ListRoles(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 2 {
		t.Errorf("got %d roles", len(roles))
	}
}
