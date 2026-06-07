import fs from "node:fs";

import path from "node:path";

import { fileURLToPath } from "node:url";

import sharp from "sharp";



const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

const darkSrc = path.join(root, "2.png");
const lightSrc = path.join(root, "1.png");



const outDir = path.join(root, "frontend", "public", "brand");

const extDir = path.join(root, "browser-extension");



fs.mkdirSync(outDir, { recursive: true });



function isPurple(r, g, b, a) {

  if (a < 8) return false;

  return b > 130 && r > 95 && g > 70 && b - g > 25 && r < 240;

}



function isNearBlack(r, g, b, a) {

  if (a < 8) return false;

  return r < 28 && g < 28 && b < 28;

}



/** Remove small purple exhaust marks; keep main cloud stroke. */

function stripExhaustDots(data, width, height) {

  const n = width * height;

  const mask = new Uint8Array(n);

  for (let i = 0; i < n; i++) {

    const o = i * 4;

    if (isPurple(data[o], data[o + 1], data[o + 2], data[o + 3])) mask[i] = 1;

  }



  const visited = new Uint8Array(n);

  const queue = [];

  const minArea = 2200;



  for (let i = 0; i < n; i++) {

    if (!mask[i] || visited[i]) continue;



    const pixels = [];

    let sumX = 0;

    let sumY = 0;

    queue.length = 0;

    queue.push(i);

    visited[i] = 1;



    while (queue.length) {

      const p = queue.pop();

      pixels.push(p);

      const x = p % width;

      const y = (p / width) | 0;

      sumX += x;

      sumY += y;



      const neighbors = [

        p - 1,

        p + 1,

        p - width,

        p + width,

      ];

      for (const q of neighbors) {

        if (q < 0 || q >= n || visited[q] || !mask[q]) continue;

        const qx = q % width;

        const qy = (q / width) | 0;

        if (Math.abs(qx - x) + Math.abs(qy - y) !== 1) continue;

        visited[q] = 1;

        queue.push(q);

      }

    }



    const area = pixels.length;

    const cx = sumX / area;

    const cy = sumY / area;

    const inExhaustZone = cx < width * 0.58 && cy > height * 0.48;



    if (area < minArea && inExhaustZone) {

      for (const p of pixels) {

        const o = p * 4;

        data[o + 3] = 0;

        mask[p] = 0;

      }

    }

  }

}



async function processIcon(buffer) {

  const { data, info } = await sharp(buffer)

    .ensureAlpha()

    .raw()

    .toBuffer({ resolveWithObject: true });



  const { width, height } = info;

  const pixels = new Uint8Array(data);



  for (let i = 0; i < width * height; i++) {

    const o = i * 4;

    const r = pixels[o];

    const g = pixels[o + 1];

    const b = pixels[o + 2];

    if (isNearBlack(r, g, b, pixels[o + 3])) {

      pixels[o + 3] = 0;

    }

  }



  stripExhaustDots(pixels, width, height);



  return sharp(pixels, { raw: { width, height, channels: 4 } })

    .trim({ threshold: 1 })

    .png();

}



async function writeIcon(srcPath, name) {
  const source = await fs.promises.readFile(srcPath);
  const png = await processIcon(source);
  const buf = await png.toBuffer();
  await sharp(buf).toFile(path.join(outDir, name));
  await sharp(buf).toFile(path.join(extDir, name));
  return buf;
}

const darkBuf = await writeIcon(darkSrc, "logo-icon.png");
await sharp(darkBuf).toFile(path.join(outDir, "logo-wordmark.png"));

await writeIcon(lightSrc, "logo-icon-light.png");

console.log("brand assets: logo-icon.png from 2.png, logo-icon-light.png from 1.png");


