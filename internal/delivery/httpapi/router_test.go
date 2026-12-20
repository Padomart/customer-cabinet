package httpapi

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rs/zerolog"

	"github.com/Padomart/customer-cabinet/assets"
	"github.com/Padomart/customer-cabinet/internal/adapter/repository"
	"github.com/Padomart/customer-cabinet/internal/adapter/storage"
	"github.com/Padomart/customer-cabinet/internal/domain"
	"github.com/Padomart/customer-cabinet/internal/usecase"
	"github.com/Padomart/customer-cabinet/web"
)

const orderPath = "/api/orders/853933"

var states = []domain.DemoState{"received", "matching", "partial", "partial_paid", "complete"}

func testRouter(t *testing.T, files fs.FS) http.Handler {
	t.Helper()
	repo, err := repository.New(assets.Files)
	if err != nil {
		t.Fatal(err)
	}
	service := usecase.Service{
		Orders: repo, Invoices: storage.InvoiceStorage{Files: assets.Files}, DemoOffer: repo.DemoOffer,
	}
	router, err := New(service, files, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func checkJSON(t *testing.T, w *httptest.ResponseRecorder, status int, dst any) {
	t.Helper()
	if w.Code != status || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON %d, got %d %v", status, w.Code, w.Header())
	}
	if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
		t.Fatal(err)
	}
}

func TestOrders(t *testing.T) {
	router := testRouter(t, web.Files)
	tests := []struct {
		state, processing, payment string
		action                     domain.ActionRequirement
		step, matched              int
		total                      domain.Money
	}{
		{"received", "received", "not_invoiced", "none", 0, 0, 0},
		{"matching", "matching", "not_invoiced", "none", 1, 4, 5473400},
		{"partial", "partially_offered", "unpaid", "optional", 2, 9, 13178600},
		{"partial_paid", "partially_offered", "paid", "none", 2, 9, 13178600},
		{"complete", "offered", "unpaid", "required", 3, 10, 13778600},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			var v orderView
			w := get(router, orderPath+"?state="+tt.state)
			checkJSON(t, w, 200, &v)
			if v.Number != "853933" || string(v.State) != tt.state || !v.Payer.IsFictional || v.Payer.INN != "0000000000" {
				t.Fatalf("unexpected order %s, state %s, payer %+v", v.Number, v.State, v.Payer)
			}
			if v.ProcessingStatus.Code != tt.processing || v.PaymentStatus.Code != tt.payment ||
				v.Next.ActionRequirement != tt.action || v.Next.Text == "" || len(v.Steps) != 4 {
				t.Fatalf("statuses %+v, %+v, next %+v", v.ProcessingStatus, v.PaymentStatus, v.Next)
			}
			for i, step := range v.Steps {
				want := "upcoming"
				if i < tt.step {
					want = "done"
				} else if i == tt.step {
					want = "current"
				}
				if step.State != want || step.Name == "" {
					t.Fatalf("step %d: %+v", i, step)
				}
			}
			s := v.Summary
			if s.Matched != tt.matched || s.Total != 10 || s.EstimatedTotalKopecks != tt.total ||
				s.IsTotalFinal != (tt.matched == 10) || (s.TotalNote == "") != s.IsTotalFinal || len(v.Items) != 10 {
				t.Fatalf("summary %+v, items %d", s, len(v.Items))
			}
			if tt.matched == 9 && !slices.Equal(s.Shipping, []shippingView{
				{"2-3 рабочих дня после оплаты", 7}, {"5-7 рабочих дней после оплаты", 2},
			}) {
				t.Fatalf("shipping %+v", s.Shipping)
			}
			var sum domain.Money
			for _, item := range v.Items {
				if item.ID > tt.matched {
					if item.Status != "pending" || item.Offer != nil {
						t.Fatalf("pending item %+v", item)
					}
					continue
				}
				if item.Status != "matched" || item.Offer == nil || item.Offer.LineTotalKopecks <= 0 {
					t.Fatalf("matched item %+v", item)
				}
				sum += item.Offer.LineTotalKopecks
			}
			if sum != tt.total {
				t.Fatalf("sum %d", sum)
			}
			inv := v.Invoice
			if inv.Available != (tt.payment != "not_invoiced") || inv.Note == "" {
				t.Fatalf("invoice %+v", inv)
			}
			if inv.Available {
				if !inv.IsTraining || inv.Number != "DEMO-853933" || inv.URL != orderPath+"/invoice?state="+tt.state {
					t.Fatalf("invoice %+v", inv)
				}
			} else if inv.Number != "" || inv.URL != "" {
				t.Fatalf("invoice should not exist: %+v", inv)
			}
			if strings.Contains(inv.DemoNotice, "не оплачено") != (tt.state == "partial_paid") {
				t.Fatalf("unexpected payment notice for %s: %q", tt.state, inv.DemoNotice)
			}
			if tt.state == "complete" && (!strings.Contains(v.Items[9].Offer.SupplierName, "демо") ||
				!strings.Contains(inv.DemoNotice, "пересобранный счёт")) {
				t.Fatal("missing demo notice")
			}
		})
	}
	if get(router, orderPath).Body.String() != get(router, orderPath+"?state=partial").Body.String() {
		t.Fatal("default state differs from partial")
	}
}

func TestInvoice(t *testing.T) {
	router := testRouter(t, web.Files)
	pdf, err := assets.Files.ReadFile("invoice-demo.pdf")
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"", "?state=partial", "?state=partial_paid", "?state=complete"} {
		w := get(router, orderPath+"/invoice"+query)
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" ||
			w.Header().Get("Content-Disposition") != `attachment; filename="invoice-demo.pdf"` ||
			!bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF")) || !bytes.Equal(w.Body.Bytes(), pdf) {
			t.Fatalf("invoice %q: %d, %v, %d bytes", query, w.Code, w.Header(), w.Body.Len())
		}
	}
}

func TestErrors(t *testing.T) {
	router := testRouter(t, web.Files)
	tests := []struct {
		url    string
		status int
		code   string
	}{
		{"/api/orders/123", 404, "order_not_found"},
		{"/api/orders/123/invoice", 404, "order_not_found"},
		{orderPath + "/invoice?state=received", 404, "invoice_not_available"},
		{orderPath + "/invoice?state=matching", 404, "invoice_not_available"},
		{orderPath + "?state=bad", 400, "unknown_state"},
		{orderPath + "/invoice?state=bad", 400, "unknown_state"},
		{"/api", 404, "not_found"},
		{"/api/missing", 404, "not_found"},
		{"/api/other.json", 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			var v errorView
			checkJSON(t, get(router, tt.url), tt.status, &v)
			if v.Code != tt.code || v.Message == "" || (tt.status == 400 && !slices.Equal(v.AllowedStates, states)) {
				t.Fatalf("error %+v", v)
			}
		})
	}
}

func TestStatesAndHealth(t *testing.T) {
	router := testRouter(t, web.Files)
	var demos []demoView
	checkJSON(t, get(router, "/api/demo-states"), 200, &demos)
	if len(demos) != len(states) {
		t.Fatalf("states %+v", demos)
	}
	for i, demo := range demos {
		if demo.Code != states[i] || demo.Name == "" {
			t.Fatalf("state %+v", demo)
		}
	}
	var health map[string]string
	checkJSON(t, get(router, "/healthz"), 200, &health)
	if health["status"] != "ok" {
		t.Fatalf("health %+v", health)
	}
}

func TestSPA(t *testing.T) {
	router := testRouter(t, fstest.MapFS{
		"dist/index.html":               {Data: []byte("index")},
		"dist/assets/index-a9B3_5dQ.js": {Data: []byte("script")},
		"dist/site.css":                 {Data: []byte("style")},
		"private.txt":                   {Data: []byte("outside")},
	})
	for _, path := range []string{"/", "/index.html", "/orders/853933?state=partial_paid", "/orders/"} {
		w := get(router, path)
		if w.Code != 200 || w.Body.String() != "index" || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d, %v, %q", path, w.Code, w.Header(), w.Body.String())
		}
	}
	w := get(router, "/assets/index-a9B3_5dQ.js")
	if w.Code != 200 || w.Body.String() != "script" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %d, %v", w.Code, w.Header())
	}
	if w := get(router, "/site.css"); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("css: %d, %v", w.Code, w.Header())
	}
	for _, path := range []string{"/missing.js", "/private.txt", "/../private.txt", "/%2e%2e/private.txt", "/assets/../index.html", "/a/%2e%2e/b"} {
		if w := get(router, path); w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/orders/853933", nil))
	if w.Code != 404 {
		t.Errorf("POST: %d", w.Code)
	}
}
