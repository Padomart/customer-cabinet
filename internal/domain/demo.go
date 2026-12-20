package domain

import (
	"errors"
	"slices"
)

type DemoState string

const (
	DemoReceived    DemoState = "received"
	DemoMatching    DemoState = "matching"
	DemoPartial     DemoState = "partial"
	DemoPartialPaid DemoState = "partial_paid"
	DemoComplete    DemoState = "complete"
)

var ErrUnknownDemoState = errors.New("unknown demo state")

func (o Order) Project(state DemoState, demoOffer Offer) (Order, error) {
	// Репозиторий может отдавать одну базовую заявку всем запросам.
	o.Items = slices.Clone(o.Items)
	for i, item := range o.Items {
		if item.Offer != nil {
			offer := *item.Offer
			o.Items[i].Offer = &offer
		}
	}
	if o.Invoice != nil {
		invoice := *o.Invoice
		o.Invoice = &invoice
	}

	switch state {
	case DemoReceived, DemoMatching:
		o.Invoice = nil
		o.Processing = Received
		if state == DemoMatching {
			o.Processing = Matching
		}
		for i, item := range o.Items {
			if state == DemoReceived || item.ID > 4 {
				o.Items[i].Offer = nil
			}
		}
	case "", DemoPartial:
		// Исходные данные уже описывают частичное предложение.
	case DemoPartialPaid:
		if o.Invoice == nil {
			return Order{}, errors.New("cannot pay a missing invoice")
		}
		o.Invoice.Payment = Paid
	case DemoComplete:
		o.Processing = Offered
		for i, item := range o.Items {
			if item.ID == 10 && item.Offer == nil {
				o.Items[i].Offer = &demoOffer
			}
		}
	default:
		return Order{}, ErrUnknownDemoState
	}
	if err := o.Validate(); err != nil {
		return Order{}, err
	}
	return o, nil
}
