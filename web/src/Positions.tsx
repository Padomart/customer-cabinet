import type { ItemView, PayerView } from './api'
import { itemPrices } from './format'
import { Icon } from './Icon'
import styles from './Positions.module.css'

function Payer({ payer }: { payer: PayerView }) {
  return (
    <aside className={'panel ' + styles.payer} aria-labelledby="payer">
      <h2 id="payer"><Icon name="building" size={22} />Плательщик</h2>
      <p className={styles.company}>{payer.name}</p>
      <dl>
        <div><dt>ИНН</dt><dd>{payer.inn}</dd></div>
        <div><dt>КПП</dt><dd>{payer.kpp}</dd></div>
        <div><dt>Адрес</dt><dd>{payer.address}</dd></div>
        <div><dt>Эл. почта</dt><dd>{payer.email}</dd></div>
      </dl>
      <p className={styles.payerNote}><Icon name="info" size={16} />{payer.note}</p>
    </aside>
  )
}

function Position({ item }: { item: ItemView }) {
  const { offer, id, quantity, unit, clientName } = item
  const { price, total } = itemPrices(offer)
  return (
    <tr className={offer === null ? styles.pending : undefined}>
      <th scope="row" className={styles.id}><span className={styles.mobile}>Позиция №</span>{id}</th>
      <td className={styles.product}>
        <div className={styles.request}>
          <span className={styles.mobile}>Вы запросили</span>
          {clientName}
        </div>
        <div className={styles.proposal}>
          <Icon name="turn" size={18} />
          {offer === null
            ? <div>
                <span className={styles.pendingLabel}><Icon name="clock" size={16} />Ожидает подбора</span>
                <p>Предложение появится после подбора. Позиция не входит в счёт и итог.</p>
              </div>
            : <div>
                <span className={styles.mobile}>Предложено</span>
                <strong>{offer.supplierName}</strong>{' '}
                <span className={styles.sku}>{offer.supplierSku}</span>
              </div>}
        </div>
      </td>
      <td className={styles.number}><span className={styles.mobile}>Кол-во</span>{quantity} {unit}</td>
      <td className={styles.number}><span className={styles.mobile}>Цена</span>{price}</td>
      <td className={styles.number}><span className={styles.mobile}>Сумма</span><strong>{total}</strong></td>
      <td className={styles.eta}>
        <span className={styles.mobile}><Icon name="truck" size={18} />Срок отгрузки</span>
        {offer === null ? 'Уточняется' : offer.shippingEta}
      </td>
    </tr>
  )
}

export function Positions({ items, payer }: { items: ItemView[]; payer: PayerView }) {
  return (
    <div className={styles.layout}>
      <section className={'panel ' + styles.positions} aria-labelledby="positions">
        <h2 id="positions">Позиции заявки <span>{items.length}</span></h2>
        <table aria-labelledby="positions">
          <thead>
            <tr>
              <th scope="col" className={styles.id}>№</th>
              <th scope="col"><span className={styles.names}>Вы запросили <Icon name="arrow" size={16} /> Предложено</span></th>
              <th scope="col" className={styles.number}>Кол-во</th>
              <th scope="col" className={styles.number}>Цена</th>
              <th scope="col" className={styles.number}>Сумма</th>
              <th scope="col" className={styles.eta}>Срок отгрузки</th>
            </tr>
          </thead>
          <tbody>
            {items.map(item => <Position item={item} key={item.id} />)}
          </tbody>
        </table>
      </section>
      <Payer payer={payer} />
    </div>
  )
}
