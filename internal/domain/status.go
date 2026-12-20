package domain

type ProcessingStatus string

const (
	Received         ProcessingStatus = "received"
	Matching         ProcessingStatus = "matching"
	PartiallyOffered ProcessingStatus = "partially_offered"
	Offered          ProcessingStatus = "offered"
)

func (s ProcessingStatus) CanTransitionTo(next ProcessingStatus) bool {
	switch s {
	case Received:
		return next == Matching
	case Matching:
		return next == PartiallyOffered || next == Offered
	case PartiallyOffered:
		return next == Offered
	default:
		return false
	}
}

type PaymentStatus string

const (
	NotInvoiced PaymentStatus = "not_invoiced"
	Unpaid      PaymentStatus = "unpaid"
	Paid        PaymentStatus = "paid"
)

func (o Order) PaymentStatus() PaymentStatus {
	if o.Invoice == nil {
		return NotInvoiced
	}
	return o.Invoice.Payment
}

type ActionRequirement string

const (
	None     ActionRequirement = "none"
	Optional ActionRequirement = "optional"
	Required ActionRequirement = "required"
)

func (o Order) ActionRequirement() ActionRequirement {
	if o.PaymentStatus() != Unpaid {
		return None
	}
	switch o.Processing {
	case PartiallyOffered:
		return Optional
	case Offered:
		return Required
	default:
		return None
	}
}
