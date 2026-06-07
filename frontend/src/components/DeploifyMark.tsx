type Props = {
  className?: string
  size?: number
}

// Simple inline mark inspired by the provided Deploify logo:
// purple cloud outline + black rocket + purple exhaust.
export function DeploifyMark({ className, size = 28 }: Props) {
  const s = Math.max(16, size)
  return (
    <svg
      className={className}
      width={s}
      height={s}
      viewBox="-6 -6 76 76"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      {/* Cloud outline */}
      <path
        d="M21.5 45.5H45.5C52 45.5 57 40.6 57 34.5C57 28.7 52.5 24 46.8 23.6C45 16.6 38.7 11.5 31.2 11.5C22.2 11.5 15 18.7 15 27.5C10 28.6 7 33 7 37.8C7 42.4 10.6 45.5 14.9 45.5"
        stroke="var(--accent-blue)"
        strokeWidth="4.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        opacity="0.95"
      />

      {/* Rocket body */}
      <path
        d="M24.6 39.8C31.8 33.8 36.2 25.2 37.4 15.4C47.4 17.3 54.3 23.7 53.4 33.7C43.6 34.9 35 39.3 29 46.5C27.5 48.3 25 48.5 23.2 46.7C21.4 44.9 21.6 42.4 23.4 40.9L24.6 39.8Z"
        fill="#0b0b0d"
        opacity="0.98"
      />

      {/* Rocket window */}
      <circle cx="41.2" cy="26.8" r="4.6" fill="#f7fbff" opacity="0.95" />

      {/* Exhaust lines */}
      <path
        d="M18.5 47.5L12.5 53.5"
        stroke="var(--accent-blue)"
        strokeWidth="4.5"
        strokeLinecap="round"
      />
      <path
        d="M26 50.5L20 56.5"
        stroke="var(--accent-blue)"
        strokeWidth="4.5"
        strokeLinecap="round"
        opacity="0.85"
      />
      <path
        d="M33.5 53.5L27.5 59.5"
        stroke="var(--accent-blue)"
        strokeWidth="4.5"
        strokeLinecap="round"
        opacity="0.75"
      />
    </svg>
  )
}

