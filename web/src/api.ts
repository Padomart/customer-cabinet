export type DemoState = 'received' | 'matching' | 'partial' | 'partial_paid' | 'complete'
type ProcessingStatus = 'received' | 'matching' | 'partially_offered' | 'offered'

export interface OrderView {
  number: string
  state: DemoState
  payer: PayerView
  processingStatus: StatusView
  paymentStatus: StatusView
  steps: StepView[]
  next: NextView
  summary: SummaryView
  items: ItemView[]
  invoice: InvoiceView
}

export interface PayerView {
  name: string
  inn: string
  kpp: string
  address: string
  email: string
  isFictional: boolean
  note: string
}

export interface StatusView {
  code: string
  name: string
  description: string
}

export interface StepView {
  code: ProcessingStatus
  name: string
  state: 'done' | 'current' | 'upcoming'
}

export interface NextView {
  text: string
  actionRequirement: 'none' | 'optional' | 'required'
}

export interface SummaryView {
  matched: number
  total: number
  estimatedTotalKopecks: number
  isTotalFinal: boolean
  totalNote: string
  shipping: ShippingView[]
}

export interface ShippingView {
  eta: string
  count: number
}

export interface ItemView {
  id: number
  clientName: string
  quantity: number
  unit: string
  status: string
  offer: OfferView | null
}

export interface OfferView {
  supplierName: string
  supplierSku: string
  unitPriceKopecks: number
  lineTotalKopecks: number
  shippingEta: string
}

export interface InvoiceView {
  available: boolean
  number?: string
  url?: string
  isTraining?: boolean
  note: string
  demoNotice?: string
}

export interface DemoView {
  code: DemoState
  name: string
}

export interface ErrorView {
  code: string
  message: string
  allowedStates?: DemoState[]
}

export async function getJSON<T>(url: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(url, { signal })
  if (!response.ok) {
    const error: ErrorView = await response.json()
    throw error
  }
  return response.json()
}
