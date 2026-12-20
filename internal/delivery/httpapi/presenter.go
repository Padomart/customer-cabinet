package httpapi

import (
	"fmt"
	"net/url"

	"github.com/Padomart/customer-cabinet/internal/domain"
)

var processing = map[domain.ProcessingStatus]statusView{
	domain.Received:         {"received", "Заявка принята", "Мы получили список товаров. Подбор ещё не начался."},
	domain.Matching:         {"matching", "Подбираем товары", "Сопоставляем позиции заявки с товарами поставщиков."},
	domain.PartiallyOffered: {"partially_offered", "Предложение готово частично", "Для части позиций уже есть цены и сроки отгрузки. Подбор продолжается."},
	domain.Offered:          {"offered", "Предложение готово", "Для каждой позиции подобран товар поставщика."},
}

var payment = map[domain.PaymentStatus]statusView{
	domain.NotInvoiced: {"not_invoiced", "Счёт ещё не выставлен", "Счёт будет доступен, когда предложение будет готово хотя бы частично."},
	domain.Unpaid:      {"unpaid", "Не оплачен", "Оплата по выставленному счёту ещё не поступила."},
	domain.Paid:        {"paid", "Оплачен", "Оплата получена за позиции, включённые в счёт."},
}

func presentOrder(o domain.Order, state domain.DemoState) orderView {
	if state == "" {
		state = domain.DemoPartial
	}
	p := o.Payer
	v := orderView{
		Number: o.Number, State: state,
		Payer: payerView{
			Name: p.Name, INN: p.INN, KPP: p.KPP, Address: p.Address,
			Email: p.Email, IsFictional: p.IsFictional, Note: p.Note,
		},
		ProcessingStatus: processing[o.Processing],
		PaymentStatus:    payment[o.PaymentStatus()],
		Steps:            presentSteps(o.Processing),
		Next:             nextView{Text: nextText(o), ActionRequirement: o.ActionRequirement()},
		Summary:          presentSummary(o),
		Invoice:          presentInvoice(o, state),
	}
	for _, item := range o.Items {
		row := itemView{
			ID: item.ID, ClientName: item.ClientName, Quantity: item.Quantity,
			Unit: item.Unit, Status: "pending",
		}
		if offer := item.Offer; offer != nil {
			row.Status = "matched"
			row.Offer = &offerView{
				SupplierName: offer.SupplierName, SupplierSKU: offer.SupplierSKU,
				UnitPriceKopecks: offer.UnitPrice, LineTotalKopecks: offer.Total(item.Quantity),
				ShippingETA: offer.ShippingETA,
			}
		}
		v.Items = append(v.Items, row)
	}
	return v
}

func presentSteps(current domain.ProcessingStatus) []stepView {
	codes := []domain.ProcessingStatus{domain.Received, domain.Matching, domain.PartiallyOffered, domain.Offered}
	steps := make([]stepView, 0, len(codes))
	state := "done"
	for _, code := range codes {
		if code == current {
			state = "current"
		}
		steps = append(steps, stepView{Code: code, Name: processing[code].Name, State: state})
		if state == "current" {
			state = "upcoming"
		}
	}
	return steps
}

func presentSummary(o domain.Order) summaryView {
	s := o.Summary()
	v := summaryView{
		Matched: s.Matched, Total: s.Total, EstimatedTotalKopecks: s.EstimatedTotal,
		IsTotalFinal: s.IsTotalFinal, Shipping: make([]shippingView, 0, len(s.Shipping)),
	}
	switch {
	case s.Matched == 0:
		v.TotalNote = "Появится после подбора"
	case s.Total-s.Matched == 1 && o.Invoice != nil:
		for _, item := range o.Items {
			if item.Offer == nil {
				v.TotalNote = fmt.Sprintf("После подбора позиции %d итог и счёт могут измениться.", item.ID)
				break
			}
		}
	case !s.IsTotalFinal:
		v.TotalNote = "Итог может измениться после подбора остальных позиций."
	}
	for _, group := range s.Shipping {
		v.Shipping = append(v.Shipping, shippingView{ETA: group.ETA, Count: group.Count})
	}
	return v
}

func nextText(o domain.Order) string {
	switch o.Processing {
	case domain.Received:
		return "Мы получили заявку. Дождитесь начала подбора товаров. От вас пока ничего не требуется."
	case domain.Matching:
		return "Подбор продолжается. Уже подобранные товары можно посмотреть ниже. От вас пока ничего не требуется."
	case domain.PartiallyOffered:
		if o.PaymentStatus() == domain.Paid {
			return "Счёт за подобранные товары оплачен. Подбор продолжается. От вас пока ничего не требуется."
		}
		return "Можно скачать счёт на подобранные товары или дождаться полного предложения."
	case domain.Offered:
		if o.ActionRequirement() == domain.Required {
			return "Все товары подобраны. Следующий шаг — оплата счёта. В этом демо платить не нужно."
		}
	}
	return "От вас пока ничего не требуется."
}

func presentInvoice(o domain.Order, state domain.DemoState) invoiceView {
	if o.Invoice == nil {
		return invoiceView{Note: payment[domain.NotInvoiced].Description}
	}
	inv := invoiceView{
		Available: true, Number: o.Invoice.Number, IsTraining: o.Invoice.IsTraining,
		Note: o.Invoice.Note,
		URL:  "/api/orders/" + url.PathEscape(o.Number) + "/invoice?state=" + url.QueryEscape(string(state)),
	}
	switch state {
	case domain.DemoPartialPaid:
		inv.DemoNotice = "Оплата показана только в демо. В исходном PDF указан статус «не оплачено»."
	case domain.DemoComplete:
		inv.DemoNotice = "В PDF 9 позиций, в реальной системе здесь был бы пересобранный счёт."
	}
	return inv
}

func presentStates(states []domain.DemoState) []demoView {
	names := map[domain.DemoState]string{
		domain.DemoReceived:    "Заявка принята",
		domain.DemoMatching:    "Подбираем товары",
		domain.DemoPartial:     "Частичное предложение",
		domain.DemoPartialPaid: "Частичное предложение оплачено",
		domain.DemoComplete:    "Полное предложение",
	}
	result := make([]demoView, 0, len(states))
	for _, state := range states {
		result = append(result, demoView{Code: state, Name: names[state]})
	}
	return result
}
