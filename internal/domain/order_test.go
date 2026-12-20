package domain

import (
	"errors"
	"math"
	"slices"
	"testing"
)

const (
	shortETA = "2-3 рабочих дня после оплаты"
	longETA  = "5-7 рабочих дней после оплаты"
)

func exampleOrder() Order {
	o := Order{
		Number:     "853933",
		Processing: PartiallyOffered,
		Invoice:    &Invoice{Number: "DEMO-853933", Filename: "invoice-demo.pdf", Payment: Unpaid},
	}
	quantities := []int64{8, 32, 12, 10, 6, 14, 8, 10, 2}
	prices := []Money{203800, 90500, 41000, 45500, 98000, 26500, 19000, 487000, 862100}
	for i, price := range prices {
		eta := shortETA
		if i >= 7 {
			eta = longETA
		}
		o.Items = append(o.Items, Item{
			ID: i + 1, ClientName: "Запрос", Quantity: quantities[i], Unit: "шт.",
			Offer: &Offer{SupplierName: "Товар", SupplierSKU: "SKU", UnitPrice: price, ShippingETA: eta},
		})
	}
	o.Items = append(o.Items, Item{ID: 10, ClientName: "Тройник DN160/110 45°", Quantity: 4, Unit: "шт."})
	return o
}

func TestProject(t *testing.T) {
	base := exampleOrder()
	demo := Offer{SupplierName: "Тройник (демо)", SupplierSKU: "TEST", UnitPrice: 12345, ShippingETA: longETA}
	partial := []ShippingGroup{{shortETA, 7}, {longETA, 2}}
	tests := []struct {
		state      DemoState
		processing ProcessingStatus
		payment    PaymentStatus
		action     ActionRequirement
		matched    int
		total      Money
		shipping   []ShippingGroup
	}{
		{"", PartiallyOffered, Unpaid, Optional, 9, 13178600, partial},
		{DemoReceived, Received, NotInvoiced, None, 0, 0, nil},
		{DemoMatching, Matching, NotInvoiced, None, 4, 5473400, []ShippingGroup{{shortETA, 4}}},
		{DemoPartial, PartiallyOffered, Unpaid, Optional, 9, 13178600, partial},
		{DemoPartialPaid, PartiallyOffered, Paid, None, 9, 13178600, partial},
		{DemoComplete, Offered, Unpaid, Required, 10, 13227980, []ShippingGroup{{shortETA, 7}, {longETA, 3}}},
	}
	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			o, err := base.Project(tt.state, demo)
			if err != nil {
				t.Fatal(err)
			}
			if o.Processing != tt.processing || o.PaymentStatus() != tt.payment || o.ActionRequirement() != tt.action {
				t.Fatalf("got %s, %s, %s", o.Processing, o.PaymentStatus(), o.ActionRequirement())
			}
			s := o.Summary()
			if s.Total != 10 || s.Matched != tt.matched || s.EstimatedTotal != tt.total ||
				s.IsTotalFinal != (tt.matched == 10) || !slices.Equal(s.Shipping, tt.shipping) {
				t.Fatalf("unexpected summary: %+v", s)
			}
			for _, item := range o.Items {
				if (item.Offer != nil) != (item.ID <= tt.matched) {
					t.Fatalf("wrong offer for item %d", item.ID)
				}
			}
		})
	}
	if _, err := base.Project("bad", demo); !errors.Is(err, ErrUnknownDemoState) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProjectionIsolation(t *testing.T) {
	base := exampleOrder()
	paid, err := base.Project(DemoPartialPaid, Offer{})
	if err != nil {
		t.Fatal(err)
	}
	paid.Items[0].Offer.UnitPrice = 1
	paid.Items[1].Offer = nil
	if base.PaymentStatus() != Unpaid || base.Summary().EstimatedTotal != 13178600 {
		t.Fatal("projection changed base order")
	}
	base.Invoice = nil
	if _, err := base.Project(DemoPartialPaid, Offer{}); err == nil {
		t.Fatal("paid without invoice")
	}
}

func TestTransitions(t *testing.T) {
	allowed := map[ProcessingStatus][]ProcessingStatus{
		Received:         {Matching},
		Matching:         {PartiallyOffered, Offered},
		PartiallyOffered: {Offered},
		Offered:          nil,
		"unknown":        nil,
	}
	for from, next := range allowed {
		for to := range allowed {
			if from.CanTransitionTo(to) != slices.Contains(next, to) {
				t.Errorf("wrong transition %s -> %s", from, to)
			}
		}
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Order)
	}{
		{"empty", func(o *Order) { o.Items = nil }},
		{"duplicate", func(o *Order) { o.Items[1].ID = 1 }},
		{"quantity", func(o *Order) { o.Items[0].Quantity = 0 }},
		{"price", func(o *Order) { o.Items[0].Offer.UnitPrice = -1 }},
		{"overflow", func(o *Order) { o.Items[1].Offer.UnitPrice = math.MaxInt64 }},
		{"received with offers", func(o *Order) { o.Processing = Received; o.Invoice = nil }},
		{"matching with invoice", func(o *Order) { o.Processing = Matching }},
		{"matching all", func(o *Order) { o.Processing = Matching; o.Items = o.Items[:9]; o.Invoice = nil }},
		{"partial none", func(o *Order) { o.Items = o.Items[9:] }},
		{"partial all", func(o *Order) { o.Items = o.Items[:9] }},
		{"offered with pending", func(o *Order) { o.Processing = Offered }},
		{"bad payment", func(o *Order) { o.Invoice.Payment = NotInvoiced }},
		{"unknown", func(o *Order) { o.Processing = "unknown" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := exampleOrder()
			tt.change(&o)
			if err := o.Validate(); err == nil {
				t.Fatal("expected invalid order")
			}
		})
	}
}

func TestPaidOffer(t *testing.T) {
	o := exampleOrder()
	o.Items = o.Items[:9]
	o.Processing = Offered
	o.Invoice.Payment = Paid
	if err := o.Validate(); err != nil {
		t.Fatal(err)
	}
	if o.ActionRequirement() != None {
		t.Fatal("paid order requires action")
	}
}

func TestMissingDemoOffer(t *testing.T) {
	if _, err := exampleOrder().Project(DemoComplete, Offer{}); err == nil {
		t.Fatal("completed without a demo offer")
	}
}

func TestUnknownShippingETA(t *testing.T) {
	o := exampleOrder()
	o.Items[0].Offer.ShippingETA = ""
	s := o.Summary()
	want := []ShippingGroup{{shortETA, 6}, {longETA, 2}}
	if s.Matched != 9 || s.EstimatedTotal != 13178600 || !slices.Equal(s.Shipping, want) {
		t.Fatalf("unexpected summary: %+v", s)
	}
}
