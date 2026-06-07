type IconProps = {
  className?: string
  size?: number
}

type FullProps = {
  className?: string
  height?: number
}

export function BrandIcon({ className, size = 32 }: IconProps) {
  const wrapStyle = {
    display: 'inline-flex',
    lineHeight: 0,
    position: 'relative' as const,
    width: size,
    height: size,
    flexShrink: 0,
  }
  const style = {
    display: 'block',
    objectFit: 'contain' as const,
    width: '100%',
    height: '100%',
    position: 'absolute' as const,
    inset: 0,
  }
  return (
    <span className={`brand-icon-wrap ${className ?? ''}`.trim()} style={wrapStyle}>
      <img
        className="brand-icon brand-icon--dark"
        src="/brand/2.png"
        alt=""
        width={size}
        height={size}
        style={style}
      />
      <img
        className="brand-icon brand-icon--light"
        src="/brand/1.png"
        alt=""
        width={size}
        height={size}
        style={style}
      />
    </span>
  )
}

export function BrandFull({ className, height = 36 }: FullProps) {
  const style = { display: 'block', objectFit: 'contain' as const, width: 'auto', height }
  return (
    <span className={`brand-icon-wrap ${className ?? ''}`.trim()} style={{ display: 'inline-flex', lineHeight: 0 }}>
      <img className="brand-icon brand-icon--dark" src="/brand/logo-wordmark.png" alt="Deploify" height={height} style={style} />
      <img className="brand-icon brand-icon--light" src="/brand/1.png" alt="Deploify" height={height} style={style} />
    </span>
  )
}
