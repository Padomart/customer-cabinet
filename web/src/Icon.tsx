const paths = {
  education: 'm2 9 10-5 10 5-10 5z M6 11v5c4 3 8 3 12 0v-5 M22 9v7',
  building: 'M3 21h18 M5 21V5a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v16 M17 9h2a2 2 0 0 1 2 2v10 M9 7h.5 M13 7h.5 M9 11h.5 M13 11h.5 M9 15h.5 M13 15h.5 M11 21v-2',
  clock: 'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0 M12 6.5V12l3.5 2',
  wallet: 'M19 8V6a2 2 0 0 0-2-2H5a2 2 0 1 0 0 4h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6 M21 12h-4a2 2 0 1 0 0 4h4',
  check: 'm5 12 4.5 4.5L19 7',
  verified: 'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0 M7.5 12l3 3 6-6',
  info: 'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0 M12 16v-5 M12 7.5v.1',
  download: 'M12 3v12m-5-5 5 5 5-5 M3 15.5v3A1.5 1.5 0 0 0 4.5 20h15a1.5 1.5 0 0 0 1.5-1.5v-3',
  box: 'm12 2 9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10 M7.5 4.5l9 5v3.7',
  receipt: 'M5 21V4a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v17l-3.5-2-3.5 2-3.5-2z M9 8h6 M9 12h6',
  truck: 'M5 17H2V5h13v12H9 M15 9h4l3 4v4h-1.5 M15 17h1.5 M9 17a2 2 0 1 1-4 0 2 2 0 1 1 4 0 M20.5 17a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
  arrow: 'M3 12h17m-6-6 6 6-6 6',
  turn: 'M5 4v8a3 3 0 0 0 3 3h12m-5-5 5 5-5 5',
  controls: 'M3 7h3m6 0h9M3 17h9m6 0h3 M12 7a3 3 0 1 1-6 0 3 3 0 1 1 6 0 M18 17a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
  up: 'm6 15 6-6 6 6',
}

export function Icon({ name, size = 20 }: { name: keyof typeof paths; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
      strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={paths[name]} />
    </svg>
  )
}
