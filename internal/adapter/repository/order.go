package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/Padomart/customer-cabinet/internal/domain"
	"github.com/Padomart/customer-cabinet/internal/usecase"
)

type Repository struct {
	order     domain.Order
	DemoOffer domain.Offer
}

func New(files fs.FS) (*Repository, error) {
	var source orderJSON
	if err := load(files, "order.json", &source); err != nil {
		return nil, err
	}
	order, err := source.toDomain()
	if err != nil {
		return nil, fmt.Errorf("order.json: %w", err)
	}

	var override struct {
		ID int `json:"id"`
		offerJSON
	}
	if err := load(files, "demo_overrides.json", &override); err != nil {
		return nil, err
	}
	demo, err := override.offerJSON.toDomain()
	if err != nil || override.ID != 10 || !strings.Contains(demo.SupplierName, "демо") {
		return nil, errors.New("demo_overrides.json: expected a demo offer for item 10")
	}
	if _, err := order.Project(domain.DemoComplete, demo); err != nil {
		return nil, fmt.Errorf("demo_overrides.json: %w", err)
	}
	return &Repository{order: order, DemoOffer: demo}, nil
}

func load(files fs.FS, name string, dst any) error {
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (r *Repository) Find(ctx context.Context, number string) (domain.Order, error) {
	if err := ctx.Err(); err != nil {
		return domain.Order{}, err
	}
	if r.order.Number != number {
		return domain.Order{}, usecase.ErrOrderNotFound
	}
	return r.order, nil
}

type orderJSON struct {
	Number         string               `json:"number"`
	Currency       string               `json:"currency"`
	PaymentStatus  domain.PaymentStatus `json:"paymentStatus"`
	ProcessedCount int                  `json:"processedCount"`
	TotalCount     int                  `json:"totalCount"`
	TotalKopecks   domain.Money         `json:"totalKopecks"`
	Payer          struct {
		Name        string `json:"name"`
		INN         string `json:"inn"`
		KPP         string `json:"kpp"`
		Address     string `json:"address"`
		Email       string `json:"email"`
		IsFictional bool   `json:"isFictional"`
		Note        string `json:"note"`
	} `json:"payer"`
	Invoice struct {
		Number     string `json:"number"`
		Filename   string `json:"filename"`
		IsTraining bool   `json:"isTraining"`
		Note       string `json:"note"`
	} `json:"invoice"`
	Items []itemJSON `json:"items"`
}

type itemJSON struct {
	ID         int           `json:"id"`
	ClientName string        `json:"clientName"`
	Quantity   int64         `json:"quantity"`
	Unit       string        `json:"unit"`
	Status     string        `json:"status"`
	LineTotal  *domain.Money `json:"lineTotalKopecks"`
	offerJSON
}

type offerJSON struct {
	SupplierName *string       `json:"supplierName"`
	SupplierSKU  *string       `json:"supplierSku"`
	UnitPrice    *domain.Money `json:"unitPriceKopecks"`
	ShippingETA  *string       `json:"shippingEta"`
}

func (src offerJSON) toDomain() (domain.Offer, error) {
	if src.SupplierName == nil || src.SupplierSKU == nil || src.UnitPrice == nil || src.ShippingETA == nil {
		return domain.Offer{}, errors.New("incomplete offer")
	}
	return domain.Offer{
		SupplierName: *src.SupplierName, SupplierSKU: *src.SupplierSKU,
		UnitPrice: *src.UnitPrice, ShippingETA: *src.ShippingETA,
	}, nil
}

func (src orderJSON) toDomain() (domain.Order, error) {
	if src.Currency != "RUB" {
		return domain.Order{}, fmt.Errorf("unsupported currency %q", src.Currency)
	}
	p, inv := src.Payer, src.Invoice
	o := domain.Order{
		Number: src.Number, Processing: domain.PartiallyOffered,
		Payer: domain.Payer{
			Name: p.Name, INN: p.INN, KPP: p.KPP, Address: p.Address,
			Email: p.Email, IsFictional: p.IsFictional, Note: p.Note,
		},
		Invoice: &domain.Invoice{
			Number: inv.Number, Filename: inv.Filename, Payment: src.PaymentStatus,
			IsTraining: inv.IsTraining, Note: inv.Note,
		},
	}
	for _, row := range src.Items {
		item := domain.Item{ID: row.ID, ClientName: row.ClientName, Quantity: row.Quantity, Unit: row.Unit}
		switch row.Status {
		case "matched":
			offer, err := row.offerJSON.toDomain()
			if err != nil {
				return domain.Order{}, fmt.Errorf("item %d: %w", row.ID, err)
			}
			if row.LineTotal == nil || offer.Total(row.Quantity) != *row.LineTotal {
				return domain.Order{}, fmt.Errorf("item %d: quantity × price differs from lineTotalKopecks", row.ID)
			}
			item.Offer = &offer
		case "pending":
			if row.offerJSON != (offerJSON{}) || row.LineTotal != nil {
				return domain.Order{}, fmt.Errorf("item %d: pending item has offer data", row.ID)
			}
		default:
			return domain.Order{}, fmt.Errorf("item %d: unknown status %q", row.ID, row.Status)
		}
		o.Items = append(o.Items, item)
	}
	if err := o.Validate(); err != nil {
		return domain.Order{}, err
	}
	s := o.Summary()
	if s.EstimatedTotal != src.TotalKopecks {
		return domain.Order{}, fmt.Errorf("sum %d differs from totalKopecks %d", s.EstimatedTotal, src.TotalKopecks)
	}
	if s.Matched != src.ProcessedCount || s.Total != src.TotalCount {
		return domain.Order{}, errors.New("item counts do not match")
	}
	return o, nil
}
