package domain

import (
	"errors"
	"fmt"
	"math"
)

type Money int64

type Order struct {
	Number     string
	Payer      Payer
	Processing ProcessingStatus
	Items      []Item
	Invoice    *Invoice
}

type Payer struct {
	Name, INN, KPP string
	Address, Email string
	IsFictional    bool
	Note           string
}

type Invoice struct {
	Number, Filename string
	Payment          PaymentStatus
	IsTraining       bool
	Note             string
}

type Item struct {
	ID         int
	ClientName string
	Quantity   int64
	Unit       string
	Offer      *Offer
}

type Offer struct {
	SupplierName string
	SupplierSKU  string
	UnitPrice    Money
	ShippingETA  string
}

func (offer Offer) Total(quantity int64) Money {
	return offer.UnitPrice * Money(quantity)
}

type ShippingGroup struct {
	ETA   string
	Count int
}

type Summary struct {
	Matched, Total int
	EstimatedTotal Money
	IsTotalFinal   bool
	Shipping       []ShippingGroup
}

func (o Order) Summary() Summary {
	s := Summary{Total: len(o.Items)}
	groups := make(map[string]int)
	for _, item := range o.Items {
		offer := item.Offer
		if offer == nil {
			continue
		}
		s.Matched++
		s.EstimatedTotal += offer.Total(item.Quantity)
		eta := offer.ShippingETA
		if eta == "" {
			continue
		}
		index, ok := groups[eta]
		if !ok {
			index = len(s.Shipping)
			groups[eta] = index
			s.Shipping = append(s.Shipping, ShippingGroup{ETA: eta})
		}
		s.Shipping[index].Count++
	}
	s.IsTotalFinal = s.Matched == s.Total
	return s
}

func (o Order) Validate() error {
	if o.Number == "" || len(o.Items) == 0 {
		return errors.New("missing order number or items")
	}
	seen := make(map[int]bool)
	var total Money
	matched := 0
	for _, item := range o.Items {
		if item.ID <= 0 || seen[item.ID] || item.Quantity <= 0 || item.ClientName == "" || item.Unit == "" {
			return fmt.Errorf("invalid or duplicate item %d", item.ID)
		}
		seen[item.ID] = true
		offer := item.Offer
		if offer == nil {
			continue
		}
		if offer.SupplierName == "" || offer.SupplierSKU == "" || offer.UnitPrice <= 0 {
			return fmt.Errorf("invalid offer for item %d", item.ID)
		}
		if offer.UnitPrice > (math.MaxInt64-total)/Money(item.Quantity) {
			return fmt.Errorf("total overflow at item %d", item.ID)
		}
		total += offer.Total(item.Quantity)
		matched++
	}

	switch o.Processing {
	case Received:
		if matched != 0 {
			return errors.New("received order already has offers")
		}
	case Matching:
		if matched == len(o.Items) {
			return errors.New("matching order has no pending items")
		}
	case PartiallyOffered:
		if matched == 0 || matched == len(o.Items) {
			return errors.New("partial order needs both matched and pending items")
		}
	case Offered:
		if matched != len(o.Items) {
			return errors.New("offered order has pending items")
		}
	default:
		return fmt.Errorf("unknown processing status %q", o.Processing)
	}

	if inv := o.Invoice; inv != nil {
		if o.Processing != PartiallyOffered && o.Processing != Offered {
			return errors.New("invoice before offer")
		}
		if inv.Number == "" || inv.Filename == "" || (inv.Payment != Unpaid && inv.Payment != Paid) {
			return errors.New("invalid invoice")
		}
	}
	return nil
}
