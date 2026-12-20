package usecase

import (
	"context"
	"errors"

	"github.com/Padomart/customer-cabinet/internal/domain"
)

var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvoiceNotAvailable = errors.New("invoice not available")
)

type OrderRepository interface {
	Find(ctx context.Context, number string) (domain.Order, error)
}

type InvoiceStorage interface {
	Read(ctx context.Context, filename string) ([]byte, error)
}

type Service struct {
	Orders    OrderRepository
	Invoices  InvoiceStorage
	DemoOffer domain.Offer
}

func (s Service) GetOrder(ctx context.Context, number string, state domain.DemoState) (domain.Order, error) {
	order, err := s.Orders.Find(ctx, number)
	if err != nil {
		return domain.Order{}, err
	}
	return order.Project(state, s.DemoOffer)
}

func (s Service) GetInvoice(ctx context.Context, number string, state domain.DemoState) (string, []byte, error) {
	order, err := s.GetOrder(ctx, number, state)
	if err != nil {
		return "", nil, err
	}
	if order.Invoice == nil {
		return "", nil, ErrInvoiceNotAvailable
	}
	filename := order.Invoice.Filename
	data, err := s.Invoices.Read(ctx, filename)
	if err != nil {
		return "", nil, err
	}
	return filename, data, nil
}

func (s Service) ListDemoStates(ctx context.Context) ([]domain.DemoState, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []domain.DemoState{
		domain.DemoReceived,
		domain.DemoMatching,
		domain.DemoPartial,
		domain.DemoPartialPaid,
		domain.DemoComplete,
	}, nil
}
