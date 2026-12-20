import { describe, expect, it } from 'vitest'
import type { SummaryView } from './api'
import { formatMoney, itemPrices, summaryTotal } from './format'

describe('Деньги в копейках', () => {
  it.each([
    [13178600, '131 786 ₽'],
    [203800, '2 038 ₽'],
    [1, '0,01 ₽'],
    [123450, '1 234,50 ₽'],
    [123456, '1 234,56 ₽'],
  ] as const)('%i → %s', (amount, result) => {
    expect(formatMoney(amount)).toBe(result)
  })
})

describe('Цена и сумма позиции', () => {
  it('показывает обе суммы для товара поставщика', () => {
    const prices = itemPrices({
      supplierName: 'Труба ПВХ', supplierSku: 'DEMO-001',
      unitPriceKopecks: 203800, lineTotalKopecks: 1630400,
      shippingEta: '2-3 рабочих дня после оплаты',
    })
    expect(prices).toEqual({ price: '2 038 ₽', total: '16 304 ₽' })
  })

  it('не показывает нулевую цену или сумму без предложения', () => {
    expect(itemPrices(null)).toEqual({ price: 'Уточняется', total: 'Уточняется' })
  })
})

describe('Итог', () => {
  const summary: SummaryView = {
    matched: 0, total: 10, estimatedTotalKopecks: 0, isTotalFinal: false,
    totalNote: 'Появится после подбора', shipping: [],
  }

  it('показывает текст из API, пока нет подобранных позиций', () => {
    expect(summaryTotal(summary)).toBe('Появится после подбора')
  })

  it('показывает сумму, даже если подобраны не все позиции', () => {
    expect(summaryTotal({ ...summary, matched: 9, estimatedTotalKopecks: 13178600 }))
      .toBe('131 786 ₽')
  })
})
