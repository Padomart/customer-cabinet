import type { InvoiceView, OrderView, StepView, SummaryView } from './api'
import { summaryTotal } from './format'
import { Icon } from './Icon'
import proposal from './proposal.svg'
import styles from './Overview.module.css'

function Invoice({ invoice }: { invoice: InvoiceView }) {
  const content = <><Icon name="download" />Скачать счёт (PDF)</>
  return (
    <div className={styles.invoice}>
      {invoice.available && invoice.url
        ? <a className="primary" href={invoice.url} download>{content}</a>
        : <button className="primary" disabled aria-describedby="invoice-note">{content}</button>}
      {invoice.number && <span>Счёт № {invoice.number}</span>}
    </div>
  )
}

function Steps({ steps }: { steps: StepView[] }) {
  return (
    <ol className={styles.steps} aria-label="Этапы обработки">
      {steps.map(({ code, state, name }, index) => (
        <li key={code} className={styles[state]} aria-current={state === 'current' ? 'step' : undefined}>
          <span className={styles.marker} aria-hidden="true">
            {state === 'done' ? <Icon name="check" size={18} /> : index + 1}
          </span>
          <span>
            <span className="srOnly">{state === 'done' ? 'Пройдено' : state === 'current' ? 'Сейчас' : 'Далее'}: </span>
            {name}
          </span>
        </li>
      ))}
    </ol>
  )
}

function Summary({ summary }: { summary: SummaryView }) {
  const { matched, total, shipping, isTotalFinal, totalNote } = summary
  return (
    <section className={'panel ' + styles.summary} aria-label="Сводка по заявке">
      <div className={styles.count}>
        <h2><Icon name="box" />Подобрано</h2>
        <p className={styles.value}>{matched} <span>из {total}</span></p>
        <progress max={total} value={matched} aria-label="Подобрано позиций" />
      </div>
      <div className={styles.total}>
        <h2><Icon name="receipt" />Итого по подобранным позициям ({matched} из {total})</h2>
        <div className={styles.amount}>
          <span className={matched ? styles.value : styles.empty}>{summaryTotal(summary)}</span>
          {matched > 0 && !isTotalFinal && <span className={styles.preliminary}>Предварительно</span>}
        </div>
        {matched > 0 && !isTotalFinal && <p className={styles.explanation}>{totalNote}</p>}
      </div>
      <div className={styles.shipping}>
        <h2><Icon name="truck" />Сроки отгрузки</h2>
        {shipping.length === 0 && <p className={styles.empty}>Уточняются</p>}
        {shipping.map(group => (
          <p key={group.eta}><strong>{group.count} поз.</strong><span>{group.eta}</span></p>
        ))}
      </div>
    </section>
  )
}

export function Overview({ order }: { order: OrderView }) {
  const { number, processingStatus, paymentStatus, next, invoice, steps, summary } = order
  const ready = processingStatus.code === 'offered'
  const paid = paymentStatus.code === 'paid'
  return (
    <>
      <div className={styles.heading}>
        <h1>Заявка №{number}</h1>
        <div className={styles.badges}>
          <span className={ready ? styles.success : styles.working}>
            <Icon name={ready ? 'verified' : 'clock'} size={17} />
            Обработка: {processingStatus.name}
            <span className="srOnly">{processingStatus.description}</span>
          </span>
          <span className={paid ? styles.success : paymentStatus.code === 'unpaid' ? styles.waiting : styles.neutral}>
            <Icon name="wallet" size={17} />
            Оплата: {paymentStatus.name}
            <span className="srOnly">{paymentStatus.description}</span>
          </span>
        </div>
      </div>
      <section className={'panel ' + styles.overview} aria-labelledby="next">
        <div className={styles.next}>
          <img src={proposal} alt="" />
          <div className={styles.instructions}>
            <h2 id="next">Что дальше</h2>
            <p>{next.text}</p>
            <p className={styles.note} id="invoice-note">
              <Icon name="info" size={16} />
              <span>{invoice.note} {invoice.demoNotice}</span>
            </p>
          </div>
          <Invoice invoice={invoice} />
        </div>
        <Steps steps={steps} />
      </section>
      <Summary summary={summary} />
    </>
  )
}
