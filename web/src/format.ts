import type { ItemView, SummaryView } from './api'

const rubles = new Intl.NumberFormat('ru-RU', {
  style: 'currency', currency: 'RUB', maximumFractionDigits: 0,
})
const withKopecks = new Intl.NumberFormat('ru-RU', {
  style: 'currency', currency: 'RUB',
})

export function formatMoney(kopecks: number): string {
  const formatter = kopecks % 100 === 0 ? rubles : withKopecks
  return formatter.format(kopecks / 100)
}

export function itemPrices(offer: ItemView['offer']) {
  if (offer === null) {
    return { price: 'Уточняется', total: 'Уточняется' }
  }
  return {
    price: formatMoney(offer.unitPriceKopecks),
    total: formatMoney(offer.lineTotalKopecks),
  }
}

export function summaryTotal(summary: SummaryView): string {
  return summary.matched === 0 ? summary.totalNote : formatMoney(summary.estimatedTotalKopecks)
}
