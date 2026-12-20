package repository

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Padomart/customer-cabinet/assets"
	"github.com/Padomart/customer-cabinet/internal/usecase"
)

func TestEmbeddedOrder(t *testing.T) {
	files, err := fs.Glob(assets.Files, "*")
	if err != nil || !slices.Equal(files, []string{"demo_overrides.json", "invoice-demo.pdf", "order.json"}) {
		t.Fatalf("unexpected embedded files %v, error %v", files, err)
	}
	repo, err := New(assets.Files)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	o, err := repo.Find(ctx, "853933")
	if err != nil {
		t.Fatal(err)
	}
	if s := o.Summary(); s.Matched != 9 || s.Total != 10 || s.EstimatedTotal != 13178600 {
		t.Fatalf("summary %+v", s)
	}
	if o.Items[9].Offer != nil || o.Items[9].Quantity != 4 || o.Items[9].ClientName != "Тройник DN160/110 45°" {
		t.Fatalf("pending item %+v", o.Items[9])
	}
	if _, err := repo.Find(ctx, "999999"); !errors.Is(err, usecase.ErrOrderNotFound) {
		t.Fatalf("unknown order: %v", err)
	}
}

func TestRejectInvalidSource(t *testing.T) {
	tests := []struct{ file, from, to, problem string }{
		{"order.json", "1630400", "1630401", "lineTotalKopecks"},
		{"order.json", "13178600", "13178599", "totalKopecks"},
		{"order.json", `"processedCount": 9`, `"processedCount": 8`, "counts"},
		{"order.json", `"unitPriceKopecks": null`, `"unitPriceKopecks": 0`, "pending"},
		{"order.json", `"DEMO-001"`, "null", "incomplete offer"},
		{"demo_overrides.json", "(демо)", "", "demo offer"},
		{"demo_overrides.json", `"id": 10`, `"id": 9`, "demo offer"},
	}
	for _, tt := range tests {
		t.Run(tt.problem, func(t *testing.T) {
			files := fstest.MapFS{}
			for _, name := range []string{"order.json", "demo_overrides.json"} {
				data, err := assets.Files.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				if name == tt.file {
					data = bytes.Replace(data, []byte(tt.from), []byte(tt.to), 1)
				}
				files[name] = &fstest.MapFile{Data: data}
			}
			if _, err := New(files); err == nil || !strings.Contains(err.Error(), tt.problem) {
				t.Fatalf("expected %q, got %v", tt.problem, err)
			}
		})
	}
}
