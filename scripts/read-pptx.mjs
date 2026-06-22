import AdmZip from 'adm-zip';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const file = path.join(ROOT, 'ВКР Логвинов Презентация (2).pptx');

const zip = new AdmZip(file);
const entries = zip.getEntries();

// Get all slide XMLs
const slides = entries.filter(e => e.entryName.match(/^ppt\/slides\/slide\d+\.xml$/))
  .sort((a, b) => {
    const na = parseInt(a.entryName.match(/\d+/)[0]);
    const nb = parseInt(b.entryName.match(/\d+/)[0]);
    return na - nb;
  });

function extractText(xml) {
  // Extract text from a:t tags
  const texts = [];
  const re = /<a:t[^>]*>([^<]*)<\/a:t>/g;
  let m;
  while ((m = re.exec(xml)) !== null) {
    const t = m[1].trim();
    if (t) texts.push(t);
  }
  return texts;
}

function extractShapes(xml) {
  // Extract shape names and their text
  const shapes = [];
  const shapeRe = /<p:sp>([\s\S]*?)<\/p:sp>/g;
  let sm;
  while ((sm = shapeRe.exec(xml)) !== null) {
    const block = sm[1];
    const nameMatch = block.match(/<p:cNvPr[^>]+name="([^"]+)"/);
    const name = nameMatch ? nameMatch[1] : 'unknown';
    const texts = extractText(block);
    if (texts.length > 0) {
      shapes.push({ name, texts });
    }
  }
  return shapes;
}

function hasImages(xml) {
  return /<p:pic>/.test(xml);
}

for (let i = 0; i < slides.length; i++) {
  const xml = slides[i].getData().toString('utf8');
  const shapes = extractShapes(xml);
  const imgs = hasImages(xml);
  
  console.log(`\n=== СЛАЙД ${i + 1} ===`);
  if (imgs) console.log('[содержит изображения]');
  for (const s of shapes) {
    console.log(`  [${s.name}]:`, s.texts.join(' | '));
  }
}

// Also check slide notes
const notes = entries.filter(e => e.entryName.match(/^ppt\/notesSlides\/notesSlide\d+\.xml$/));
if (notes.length > 0) {
  console.log('\n=== ЗАМЕТКИ ===');
  for (const n of notes) {
    const xml = n.getData().toString('utf8');
    const texts = extractText(xml);
    if (texts.length > 0) console.log(n.entryName, texts.join(' '));
  }
}
