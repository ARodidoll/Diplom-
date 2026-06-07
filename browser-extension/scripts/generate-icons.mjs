import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import sharp from "sharp";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const root = path.resolve(__dirname, "..");
const source = path.join(root, "logo-icon.png");

if (!fs.existsSync(source)) {
  console.error("Missing logo-icon.png in browser-extension/");
  process.exit(1);
}

const sizes = [16, 32, 48, 128];

for (const size of sizes) {
  const out = path.join(root, `icon-${size}.png`);
  await sharp(source)
    .resize(size, size, { fit: "contain", background: { r: 0, g: 0, b: 0, alpha: 0 } })
    .png()
    .toFile(out);
  console.log("wrote", out);
}
