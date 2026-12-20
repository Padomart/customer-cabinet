package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Padomart/customer-cabinet/internal/domain"
)

type fakeRepository struct{}

func (fakeRepository) Find(ctx context.Context, number string) (domain.Order, error) {
	if err := ctx.Err(); err != nil {
		return domain.Order{}, err
	}
	if number != "853933" {
		return domain.Order{}, ErrOrderNotFound
	}
	return domain.Order{
		Number:     number,
		Processing: domain.PartiallyOffered,
		Items: []domain.Item{
			{ID: 1, ClientName: "Труба", Quantity: 8, Unit: "шт.", Offer: &domain.Offer{
				SupplierName: "Труба ПВХ", SupplierSKU: "DEMO-001", UnitPrice: 203800,
			}},
			{ID: 10, ClientName: "Тройник", Quantity: 4, Unit: "шт."},
		},
		Invoice: &domain.Invoice{Number: "DEMO-853933", Filename: "invoice-demo.pdf", Payment: domain.Unpaid},
	}, nil
}

type fakeStorage struct {
	calls int
	err   error
}

func (f *fakeStorage) Read(ctx context.Context, filename string) ([]byte, error) {
	f.calls++
	if filename != "invoice-demo.pdf" {
		return nil, errors.New("wrong filename")
	}
	if f.err != nil {
		return nil, f.err
	}
	return []byte("document"), ctx.Err()
}

func TestGetOrder(t *testing.T) {
	s := Service{Orders: fakeRepository{}}
	o, err := s.GetOrder(context.Background(), "853933", domain.DemoPartialPaid)
	if err != nil || o.PaymentStatus() != domain.Paid || o.Number != "853933" {
		t.Fatalf("got order %+v, error %v", o, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.GetOrder(ctx, "853933", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestGetInvoice(t *testing.T) {
	readErr := errors.New("read failed")
	tests := []struct {
		number string
		state  domain.DemoState
		fail   error
		want   error
		calls  int
	}{
		{"853933", "", nil, nil, 1},
		{"853933", domain.DemoReceived, nil, ErrInvoiceNotAvailable, 0},
		{"853933", domain.DemoMatching, nil, ErrInvoiceNotAvailable, 0},
		{"853933", domain.DemoPartial, nil, nil, 1},
		{"853933", domain.DemoPartialPaid, nil, nil, 1},
		{"853933", domain.DemoComplete, nil, nil, 1},
		{"853933", "bad", nil, domain.ErrUnknownDemoState, 0},
		{"missing", "", nil, ErrOrderNotFound, 0},
		{"853933", domain.DemoPartial, readErr, readErr, 1},
	}
	for _, tt := range tests {
		t.Run(tt.number+"/"+string(tt.state), func(t *testing.T) {
			storage := &fakeStorage{err: tt.fail}
			s := Service{
				Orders: fakeRepository{}, Invoices: storage,
				DemoOffer: domain.Offer{SupplierName: "Тройник (демо)", SupplierSKU: "TEST", UnitPrice: 12345},
			}
			name, data, err := s.GetInvoice(context.Background(), tt.number, tt.state)
			if !errors.Is(err, tt.want) || storage.calls != tt.calls {
				t.Fatalf("error %v, reads %d", err, storage.calls)
			}
			if err == nil && (name != "invoice-demo.pdf" || string(data) != "document") {
				t.Fatalf("unexpected result %q, %q", name, data)
			}
		})
	}
}

func TestListDemoStates(t *testing.T) {
	s := Service{}
	states, err := s.ListDemoStates(context.Background())
	want := []domain.DemoState{"received", "matching", "partial", "partial_paid", "complete"}
	if err != nil || !slices.Equal(states, want) {
		t.Fatalf("states %v, error %v", states, err)
	}
}

func TestListDemoStatesCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Service{}).ListDemoStates(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
