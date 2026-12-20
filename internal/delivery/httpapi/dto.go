package httpapi

import "github.com/Padomart/customer-cabinet/internal/domain"

type orderView struct {
	Number           string           `json:"number"`
	State            domain.DemoState `json:"state"`
	Payer            payerView        `json:"payer"`
	ProcessingStatus statusView       `json:"processingStatus"`
	PaymentStatus    statusView       `json:"paymentStatus"`
	Steps            []stepView       `json:"steps"`
	Next             nextView         `json:"next"`
	Summary          summaryView      `json:"summary"`
	Items            []itemView       `json:"items"`
	Invoice          invoiceView      `json:"invoice"`
}

type payerView struct {
	Name        string `json:"name"`
	INN         string `json:"inn"`
	KPP         string `json:"kpp"`
	Address     string `json:"address"`
	Email       string `json:"email"`
	IsFictional bool   `json:"isFictional"`
	Note        string `json:"note"`
}

type statusView struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type stepView struct {
	Code  domain.ProcessingStatus `json:"code"`
	Name  string                  `json:"name"`
	State string                  `json:"state"`
}

type nextView struct {
	Text              string                   `json:"text"`
	ActionRequirement domain.ActionRequirement `json:"actionRequirement"`
}

type summaryView struct {
	Matched               int            `json:"matched"`
	Total                 int            `json:"total"`
	EstimatedTotalKopecks domain.Money   `json:"estimatedTotalKopecks"`
	IsTotalFinal          bool           `json:"isTotalFinal"`
	TotalNote             string         `json:"totalNote"`
	Shipping              []shippingView `json:"shipping"`
}

type shippingView struct {
	ETA   string `json:"eta"`
	Count int    `json:"count"`
}

type itemView struct {
	ID         int        `json:"id"`
	ClientName string     `json:"clientName"`
	Quantity   int64      `json:"quantity"`
	Unit       string     `json:"unit"`
	Status     string     `json:"status"`
	Offer      *offerView `json:"offer"`
}

type offerView struct {
	SupplierName     string       `json:"supplierName"`
	SupplierSKU      string       `json:"supplierSku"`
	UnitPriceKopecks domain.Money `json:"unitPriceKopecks"`
	LineTotalKopecks domain.Money `json:"lineTotalKopecks"`
	ShippingETA      string       `json:"shippingEta"`
}

type invoiceView struct {
	Available  bool   `json:"available"`
	Number     string `json:"number,omitempty"`
	URL        string `json:"url,omitempty"`
	IsTraining bool   `json:"isTraining,omitempty"`
	Note       string `json:"note"`
	DemoNotice string `json:"demoNotice,omitempty"`
}

type demoView struct {
	Code domain.DemoState `json:"code"`
	Name string           `json:"name"`
}

type errorView struct {
	Code          string             `json:"code"`
	Message       string             `json:"message"`
	AllowedStates []domain.DemoState `json:"allowedStates,omitempty"`
}
