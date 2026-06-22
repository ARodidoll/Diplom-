import AdmZip from 'adm-zip';
import path from 'path';
import fs from 'fs';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..');
const file = path.join(ROOT, 'ВКР Логвинов Презентация (2).pptx');

const zip = new AdmZip(file);

// Extract slide 2 XML fully to understand layout
const s2 = zip.getEntry('ppt/slides/slide2.xml');
const xml2 = s2.getData().toString('utf8');
// Find all sp:xfrm (positions) for shapes
const spBlocks = xml2.match(/<p:sp>[\s\S]*?<\/p:sp>/g) || [];
console.log('=== СЛАЙД 2 SHAPES ===');
for (const sp of spBlocks) {
  const name = (sp.match(/<p:cNvPr[^>]+name="([^"]+)"/) || [])[1] || '?';
  const xfrm = sp.match(/<a:xfrm[^>]*>([\s\S]*?)<\/a:xfrm>/);
  const off = xfrm ? xfrm[0].match(/<a:off x="(\d+)" y="(\d+)"/) : null;
  const ext = xfrm ? xfrm[0].match(/<a:ext cx="(\d+)" cy="(\d+)"/) : null;
  const texts = [];
  const re = /<a:t[^>]*>([^<]*)<\/a:t>/g; let m;
  while ((m = re.exec(sp)) !== null) { if (m[1].trim()) texts.push(m[1].trim()); }
  const fills = sp.match(/val="([A-F0-9]{6})"/g)?.map(v => v.replace(/val="|"/g,'')) || [];
  if (off) {
    const x = Math.round(parseInt(off[1])/914400*25.4/10)/10;
    const y = Math.round(parseInt(off[2])/914400*25.4/10)/10;
    const cx = Math.round(parseInt(ext[1])/914400*25.4/10)/10;
    const cy = Math.round(parseInt(ext[2])/914400*25.4/10)/10;
    console.log(`  [${name}] pos:(${x}cm,${y}cm) size:(${cx}cm×${cy}cm) fills:[${fills.join(',')}] text: "${texts.join(' | ')}"`);
  }
}

// Slide 3
const s3 = zip.getEntry('ppt/slides/slide3.xml');
const xml3 = s3.getData().toString('utf8');
const spBlocks3 = xml3.match(/<p:sp>[\s\S]*?<\/p:sp>/g) || [];
console.log('\n=== СЛАЙД 3 SHAPES ===');
for (const sp of spBlocks3) {
  const name = (sp.match(/<p:cNvPr[^>]+name="([^"]+)"/) || [])[1] || '?';
  const xfrm = sp.match(/<a:xfrm[^>]*>([\s\S]*?)<\/a:xfrm>/);
  const off = xfrm ? xfrm[0].match(/<a:off x="(\d+)" y="(\d+)"/) : null;
  const ext = xfrm ? xfrm[0].match(/<a:ext cx="(\d+)" cy="(\d+)"/) : null;
  const texts = [];
  const re = /<a:t[^>]*>([^<]*)<\/a:t>/g; let m;
  while ((m = re.exec(sp)) !== null) { if (m[1].trim()) texts.push(m[1].trim()); }
  const fills = sp.match(/val="([A-F0-9]{6})"/g)?.map(v => v.replace(/val="|"/g,'')) || [];
  if (off) {
    const x = Math.round(parseInt(off[1])/914400*25.4/10)/10;
    const y = Math.round(parseInt(off[2])/914400*25.4/10)/10;
    const cx = Math.round(parseInt(ext[1])/914400*25.4/10)/10;
    const cy = Math.round(parseInt(ext[2])/914400*25.4/10)/10;
    console.log(`  [${name}] pos:(${x}cm,${y}cm) size:(${cx}cm×${cy}cm) fills:[${fills.join(',')}] text: "${texts.join(' | ')}"`);
  }
}

// Extract image2 (small, likely logo)
const img2 = zip.getEntry('ppt/media/image2.png');
if (img2) {
  fs.writeFileSync(path.join(ROOT, 'temp_img2.png'), img2.getData());
  console.log('\nExtracted image2.png');
}
