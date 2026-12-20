package storage

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/Padomart/customer-cabinet/assets"
)

func TestInvoiceStorage(t *testing.T) {
	storage := InvoiceStorage{Files: assets.Files}
	ctx, cancel := context.WithCancel(context.Background())
	data, err := storage.Read(ctx, "invoice-demo.pdf")
	if err != nil || len(data) == 0 {
		t.Fatalf("invoice: %d bytes, %v", len(data), err)
	}
	for _, name := range []string{"order.json", "demo_overrides.json", "../invoice-demo.pdf"} {
		if _, err := storage.Read(ctx, name); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("unexpected read for %q: %v", name, err)
		}
	}
	cancel()
	if _, err := storage.Read(ctx, "invoice-demo.pdf"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read: %v", err)
	}
}
