import { useEffect, useRef, useState } from 'react'
import { getJSON, type DemoView, type ErrorView, type OrderView } from './api'
import { Icon } from './Icon'
import { Overview } from './Overview'
import { Positions } from './Positions'
import mark from './mark.svg'
import styles from './App.module.css'

function useResource<T>(url: string) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState<ErrorView>()
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    setError(undefined)
    getJSON<T>(url, controller.signal).then(result => {
      if (!controller.signal.aborted) setData(result)
    }).catch(reason => {
      if (controller.signal.aborted) return
      setError(reason?.code && reason?.message && typeof reason.code === 'string'
        ? reason
        : { code: 'network', message: 'Проверьте подключение к сети и повторите попытку.' })
    })
    return () => controller.abort()
  }, [url, attempt])

  return { data, error, retry: () => setAttempt(n => n + 1) }
}

function DemoPanel({ state }: { state: string }) {
  const { data, error, retry } = useResource<DemoView[]>('/api/demo-states')
  const current = data?.find(demo => demo.code === state)
  const [open, setOpen] = useState(false)
  const toggle = useRef<HTMLButtonElement>(null)
  return (
    <aside className={styles.demo} aria-label="Демо"
      onBlur={event => {
        if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false)
      }}
      onKeyDown={event => {
        if (event.key === 'Escape') {
          setOpen(false)
          toggle.current?.focus()
        }
      }}>
      <button ref={toggle} type="button" aria-expanded={open} aria-controls="demos"
        onClick={() => setOpen(!open)}>
        <Icon name="controls" size={17} /> Демо: состояние заявки
        {current && <span>{current.name}</span>}
        <Icon name="up" size={16} />
      </button>
      <nav hidden={!open} id="demos" aria-label="Состояния заявки">
        {error && <button type="button" onClick={retry}>Повторить загрузку</button>}
        {!error && !data && <span>Загрузка…</span>}
        {data?.map(demo => (
          <a href={'?state=' + demo.code} key={demo.code}
            aria-current={state === demo.code ? 'page' : undefined}>
            {demo.name}
            {state === demo.code && <Icon name="check" size={17} />}
          </a>
        ))}
      </nav>
    </aside>
  )
}

function Skeleton() {
  return (
    <div className={styles.skeleton} role="status" aria-label="Загрузка заявки">
      <div /><div /><div /><div />
    </div>
  )
}

function OrderPage({ number, state }: { number: string; state: string }) {
  const { data, error, retry } = useResource<OrderView>(
    '/api/orders/' + encodeURIComponent(number) + '?state=' + encodeURIComponent(state),
  )

  useEffect(() => {
    if (data) document.title = 'Заявка №' + data.number + ' · Кабинет покупателя'
  }, [data])

  if (error) {
    const missing = error.code === 'order_not_found'
    return (
      <section className={styles.error} role="alert">
        <h1>{missing ? '404 · Заявка не найдена' : 'Не удалось открыть заявку'}</h1>
        <p>{missing ? 'Проверьте номер заявки в ссылке.' : error.message}</p>
        {missing || error.code === 'unknown_state'
          ? <a className="primary" href="/">Открыть учебную заявку</a>
          : <button className="primary" type="button" onClick={retry}>Повторить</button>}
      </section>
    )
  }
  if (!data) return <Skeleton />

  return (
    <>
      <Overview order={data} />
      <Positions items={data.items} payer={data.payer} />
    </>
  )
}

export function App() {
  const state = new URLSearchParams(location.search).get('state') || 'partial'
  const number = location.pathname.match(/^\/orders\/([^/]+)\/?$/)?.[1] ?? '853933'

  return (
    <>
      <header className={styles.header}>
        <div className="container">
          <div className={styles.brand}><img src={mark} alt="" />Кабинет покупателя</div>
          <span className={styles.training}><Icon name="education" /> Учебные данные</span>
        </div>
      </header>
      <main className="container">
        <OrderPage number={number} state={state} />
      </main>
      <DemoPanel state={state} />
    </>
  )
}
