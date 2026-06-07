import { API_URL } from '../lib/api'
import { BrandIcon } from '../components/BrandLogo'

const GithubIcon = () => (
  <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
    <path d="M12 0C5.374 0 0 5.373 0 12c0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23A11.509 11.509 0 0112 5.803c1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.929.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576C20.566 21.797 24 17.3 24 12c0-6.627-5.373-12-12-12z" />
  </svg>
)

const highlights = [
  {
    title: 'Analyze',
    text: 'Detect stack and app type from your repo',
    icon: (
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
        <circle cx="11" cy="11" r="7" />
        <path d="M20 20l-3.5-3.5" strokeLinecap="round" />
      </svg>
    ),
  },
  {
    title: 'Build',
    text: 'Generate Dockerfile and validate deploy targets',
    icon: (
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
        <path d="M4 7h16v10H4z" />
        <path d="M8 7V5h8v2M9 12h6" strokeLinecap="round" />
      </svg>
    ),
  },
  {
    title: 'Deploy',
    text: 'Push to Kubernetes or remote SSH in one click',
    icon: (
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
        <path d="M12 3v18M5 10l7-7 7 7" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    ),
  },
  {
    title: 'Observe',
    text: 'Logs, health, files, and metrics in one view',
    icon: (
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
        <path d="M4 18V6M10 18V10M16 18v-6M20 18V4" strokeLinecap="round" />
      </svg>
    ),
  },
]

export function LoginPage() {
  return (
    <div className="lp-root">
      <section className="lp-showcase" aria-label="Deploify overview">
        <div className="lp-glow lp-glow--a" aria-hidden="true" />
        <div className="lp-glow lp-glow--b" aria-hidden="true" />

        <header className="lp-showcase-top">
          <div className="lp-brand-lockup">
            <BrandIcon size={64} />
            <span className="lp-brand-name">Deploify</span>
          </div>
        </header>

        <div className="lp-showcase-main">
          <h1 className="lp-headline">
            From repository
            <span className="lp-headline-accent"> to production</span>
          </h1>
          <p className="lp-lead">
            One workspace for GitHub repos, container builds, deployments, and live service health.
          </p>

          <div className="lp-flow" aria-hidden="true">
            <span>Repo</span>
            <span className="lp-flow-arrow" />
            <span>Image</span>
            <span className="lp-flow-arrow" />
            <span>Deploy</span>
            <span className="lp-flow-arrow" />
            <span>Monitor</span>
          </div>

          <div className="lp-grid">
            {highlights.map((item) => (
              <article key={item.title} className="lp-tile">
                <div className="lp-tile-icon">{item.icon}</div>
                <h3 className="lp-tile-title">{item.title}</h3>
                <p className="lp-tile-text">{item.text}</p>
              </article>
            ))}
          </div>
        </div>

        <footer className="lp-showcase-foot">
          <span>GitHub OAuth</span>
          <span className="lp-foot-sep" aria-hidden="true" />
          <span>Encrypted sessions</span>
          <span className="lp-foot-sep" aria-hidden="true" />
          <span>K8s and SSH targets</span>
        </footer>
      </section>

      <section className="lp-right" aria-label="Sign in">
        <div className="lp-card">
          <div className="lp-card-eyebrow">Sign in</div>
          <h2 className="lp-card-title">Welcome back</h2>
          <p className="lp-card-sub">
            Sign in with GitHub to access your projects and deployment settings.
          </p>

          <button
            type="button"
            className="lp-gh-btn"
            onClick={() => { window.location.href = `${API_URL}/auth/github/login` }}
          >
            <GithubIcon />
            Continue with GitHub
          </button>

          <div className="lp-divider"><span>OAuth</span></div>

          <p className="lp-terms">
            No passwords required. Access is granted via GitHub OAuth and an encrypted session on the backend.
          </p>
        </div>
      </section>
    </div>
  )
}
