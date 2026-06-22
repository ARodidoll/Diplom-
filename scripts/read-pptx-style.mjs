import AdmZip from 'adm-zip';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const file = path.join(ROOT, 'ВКР Логвинов Презентация (2).pptx');

const zip = new AdmZip(file);

// Theme colors
const themeEntry = zip.getEntry('ppt/theme/theme1.xml');
if (themeEntry) {
  const xml = themeEntry.getData().toString('utf8');
  const colorMatches = xml.match(/<a:(?:dk1|dk2|lt1|lt2|accent\d|hlink|folHlink)[^>]*>[\s\S]*?<a:srgbClr val="([A-F0-9]+)"/g);
  console.log('=== ТЕМА ЦВЕТА ===');
  if (colorMatches) colorMatches.forEach(m => {
    const tag = m.match(/<a:(\w+)/)[1];
    const col = m.match(/val="([A-F0-9]+)"/)[1];
    console.log(tag, '#' + col);
  });
  const fontMatches = xml.match(/<a:(?:latin|ea|cs|font)[^>]+typeface="([^"]+)"/g);
  console.log('\n=== ШРИФТЫ ТЕМЫ ===');
  if (fontMatches) fontMatches.slice(0, 10).forEach(f => console.log(f));
}

// Check slide 1 for background and text colors
const slide1 = zip.getEntry('ppt/slides/slide1.xml');
if (slide1) {
  const xml = slide1.getData().toString('utf8');
  console.log('\n=== СЛАЙД 1 ЦВЕТА ===');
  const bgMatch = xml.match(/<p:bg>[\s\S]*?<\/p:bg>/);
  if (bgMatch) console.log('Background:', bgMatch[0].substring(0, 300));
  const solidFills = xml.match(/<a:solidFill>[\s\S]*?<\/a:solidFill>/g);
  if (solidFills) {
    const colors = new Set();
    solidFills.forEach(s => {
      const c = s.match(/val="([A-F0-9]+)"/);
      if (c) colors.add('#' + c[1]);
    });
    console.log('Colors used:', [...colors].join(', '));
  }
}

// Check slide 2 layout
const slide2 = zip.getEntry('ppt/slides/slide2.xml');
if (slide2) {
  const xml = slide2.getData().toString('utf8');
  const solidFills = xml.match(/<a:solidFill>[\s\S]*?<\/a:solidFill>/g);
  if (solidFills) {
    const colors = new Set();
    solidFills.forEach(s => {
      const c = s.match(/val="([A-F0-9]+)"/);
      if (c) colors.add('#' + c[1]);
    });
    console.log('\n=== СЛАЙД 2 ЦВЕТА ===', [...colors].join(', '));
  }
  // Font sizes
  const fontSizes = xml.match(/sz="(\d+)"/g);
  if (fontSizes) {
    const sizes = new Set(fontSizes.map(m => parseInt(m.match(/\d+/)[0])/100 + 'pt'));
    console.log('Font sizes:', [...sizes].join(', '));
  }
}

// Check slide layout
const layout = zip.getEntry('ppt/slideLayouts/slideLayout2.xml');
if (layout) {
  const xml = layout.getData().toString('utf8');
  const solidFills = xml.match(/<a:solidFill>[\s\S]*?<\/a:solidFill>/g);
  if (solidFills) {
    const colors = new Set();
    solidFills.forEach(s => {
      const c = s.match(/val="([A-F0-9]+)"/);
      if (c) colors.add('#' + c[1]);
    });
    console.log('\n=== LAYOUT 2 ЦВЕТА ===', [...colors].join(', '));
  }
}

// Slide master colors
const master = zip.getEntry('ppt/slideMasters/slideMaster1.xml');
if (master) {
  const xml = master.getData().toString('utf8');
  const solidFills = xml.match(/<a:solidFill>[\s\S]*?<\/a:solidFill>/g);
  if (solidFills) {
    const colors = new Set();
    solidFills.forEach(s => {
      const c = s.match(/val="([A-F0-9]+)"/);
      if (c) colors.add('#' + c[1]);
    });
    console.log('\n=== MASTER ЦВЕТА ===', [...colors].join(', '));
  }
  const fonts = xml.match(/typeface="([^"]+)"/g);
  if (fonts) {
    const fset = new Set(fonts.map(f => f.match(/"([^"]+)"/)[1]));
    console.log('Master fonts:', [...fset].join(', '));
  }
}

// List all images/media
const media = zip.getEntries().filter(e => e.entryName.startsWith('ppt/media/'));
console.log('\n=== МЕДИА ===', media.map(e => `${e.entryName} (${Math.round(e.header.size/1024)}KB)`).join('\n'));
