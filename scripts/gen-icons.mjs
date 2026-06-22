/**
 * Exports each site icon as a tiny SVG file so PptxGenJS can embed them.
 * Paths taken verbatim from DashboardPage.tsx and DeploifyMark.tsx.
 */
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ICONS_DIR = path.join(__dirname, '..', 'icons');
fs.mkdirSync(ICONS_DIR, { recursive: true });

const STROKE = '#8B5CF6';   // brand purple
const SW     = '2.2';       // stroke-width
const FILL   = 'none';

function svg(viewBox, content, fill = FILL) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${viewBox}" ` +
         `width="48" height="48" fill="${fill}" ` +
         `stroke="${STROKE}" stroke-width="${SW}" ` +
         `stroke-linecap="round" stroke-linejoin="round">${content}</svg>`;
}

const icons = {
  // repo / project (folder)
  'repo.svg': svg('0 0 24 24',
    '<path d="M3 7.8A1.8 1.8 0 0 1 4.8 6h5l1.4 1.8H19.2A1.8 1.8 0 0 1 21 9.6v8.6' +
    'A1.8 1.8 0 0 1 19.2 20H4.8A1.8 1.8 0 0 1 3 18.2z"/>'),

  // deploy / rocket (from DeploifyMark paths, simplified to outline)
  'deploy.svg': svg('0 0 24 24',
    '<path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91' +
    'a2.18 2.18 0 0 0-2.91-.09z"/>' +
    '<path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11' +
    'a22.35 22.35 0 0 1-4 2z"/>' +
    '<path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/>' +
    '<path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/>'),

  // analyze / search
  'analyze.svg': svg('0 0 24 24',
    '<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/>'),

  // metrics / bar chart (from DashboardPage)
  'metrics.svg': svg('0 0 24 24',
    '<path d="M4 18V6M10 18V10M16 18v-6M20 18V4"/>'),

  // CPU / waveform
  'cpu.svg': svg('0 0 24 24',
    '<path d="M4 12h5l2-4 2 8 2-4h5"/>'),

  // memory / chip
  'memory.svg': svg('0 0 24 24',
    '<path d="M8 5h8v14H8z"/><path d="M10 8h4M10 11h4M10 14h4"/>'),

  // rollback / rotate
  'rollback.svg': svg('0 0 24 24',
    '<polyline points="1 4 1 10 7 10"/>' +
    '<path d="M3.51 15a9 9 0 1 0 2.13-9.36L1 10"/>'),

  // auth / github
  'github.svg': `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" ` +
    `width="48" height="48" fill="${STROKE}" stroke="none">` +
    `<path d="M12 0C5.374 0 0 5.373 0 12c0 5.302 3.438 9.8 8.207 11.387` +
    `.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416` +
    `-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729` +
    `1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997` +
    `.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931` +
    `0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0` +
    `1.008-.322 3.301 1.23A11.509 11.509 0 0112 5.803c1.02.005 2.047.138` +
    `3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118` +
    `3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.929` +
    `.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576` +
    `C20.566 21.797 24 17.3 24 12c0-6.627-5.373-12-12-12z"/></svg>`,

  // success / check
  'check.svg': svg('0 0 24 24',
    '<path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>' +
    '<polyline points="22 4 12 14.01 9 11.01"/>'),

  // error / alert circle
  'error.svg': svg('0 0 24 24',
    '<circle cx="12" cy="12" r="9"/>' +
    '<path d="M12 8v5"/><path d="M12 16h.01"/>'),

  // clock / latency
  'clock.svg': svg('0 0 24 24',
    '<circle cx="12" cy="12" r="9"/><path d="M12 6v6l3 2"/>'),

  // monitor / observability
  'monitor.svg': svg('0 0 24 24',
    '<rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>' +
    '<line x1="8" y1="21" x2="16" y2="21"/>' +
    '<line x1="12" y1="17" x2="12" y2="21"/>'),

  // server / database
  'server.svg': svg('0 0 24 24',
    '<rect x="2" y="2" width="20" height="8" rx="2" ry="2"/>' +
    '<rect x="2" y="14" width="20" height="8" rx="2" ry="2"/>' +
    '<line x1="6" y1="6" x2="6.01" y2="6"/>' +
    '<line x1="6" y1="18" x2="6.01" y2="18"/>'),

  // target / goal
  'target.svg': svg('0 0 24 24',
    '<circle cx="12" cy="12" r="10"/>' +
    '<circle cx="12" cy="12" r="6"/>' +
    '<circle cx="12" cy="12" r="2"/>'),

  // code / tech
  'code.svg': svg('0 0 24 24',
    '<polyline points="16 18 22 12 16 6"/>' +
    '<polyline points="8 6 2 12 8 18"/>'),

  // compare / analogues
  'compare.svg': svg('0 0 24 24',
    '<line x1="18" y1="20" x2="18" y2="10"/>' +
    '<line x1="12" y1="20" x2="12" y2="4"/>' +
    '<line x1="6" y1="20" x2="6" y2="14"/>'),
};

for (const [name, content] of Object.entries(icons)) {
  fs.writeFileSync(path.join(ICONS_DIR, name), content, 'utf8');
}
console.log('Icons written to', ICONS_DIR);
console.log(Object.keys(icons).join(', '));
