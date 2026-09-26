#!/usr/bin/env node
// Site ikonlarını uygulama ikonundan üretir: ios/Yabidi/Assets.xcassets/AppIcon.appiconset/AppIcon.png (1024 × 1024).
//
//   npm run icons
//
// Çıktılar (public/, repoya girer):
//   apple-touch-icon.png   180 × 180, köşesiz (iOS kendisi yuvarlar)
//   icon-192.png, icon-512.png   site.webmanifest için, köşesiz
//   favicon.ico            16, 32 ve 48 px PNG katmanları; köşeler yuvarlatılmış (sekme çubuğunda uygulama ikonu gibi görünsün)
//   favicon-32.png         aynı, tek boyut (<link rel="icon" type="image/png">)
// Uygulama ikonu değişince yeniden çalıştır. sharp, astro ile birlikte kurulur.
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import sharp from 'sharp';

const WEB = join(dirname(fileURLToPath(import.meta.url)), '..');
const SOURCE = join(WEB, '..', 'ios', 'Yabidi', 'Assets.xcassets', 'AppIcon.appiconset', 'AppIcon.png');
const OUT = join(WEB, 'public');
mkdirSync(OUT, { recursive: true });

/** Köşesiz kare; iOS ve Android başlangıç ekranı ikonu kendi maskesini uygular. */
async function square(size) {
  return sharp(SOURCE).resize(size, size, { kernel: 'lanczos3' }).png({ compressionLevel: 9 }).toBuffer();
}

/** iOS ikon köşesine yakın (%22,5) yuvarlatılmış kare; favicon için. */
async function rounded(size) {
  const r = Math.round(size * 0.225);
  const mask = Buffer.from(
    `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}"><rect width="${size}" height="${size}" rx="${r}" ry="${r}" fill="#fff"/></svg>`,
  );
  return sharp(SOURCE)
    .resize(size, size, { kernel: 'lanczos3' })
    .ensureAlpha()
    .composite([{ input: mask, blend: 'dest-in' }])
    .png({ compressionLevel: 9 })
    .toBuffer();
}

/** PNG katmanlı ICO (Windows Vista ve sonrası, bütün güncel tarayıcılar). */
function ico(images) {
  const header = Buffer.alloc(6);
  header.writeUInt16LE(0, 0); // ayrılmış
  header.writeUInt16LE(1, 2); // 1 = simge
  header.writeUInt16LE(images.length, 4);
  const entries = [];
  let offset = 6 + images.length * 16;
  for (const { size, data } of images) {
    const entry = Buffer.alloc(16);
    entry.writeUInt8(size >= 256 ? 0 : size, 0); // genişlik
    entry.writeUInt8(size >= 256 ? 0 : size, 1); // yükseklik
    entry.writeUInt8(0, 2); // renk paleti yok
    entry.writeUInt8(0, 3); // ayrılmış
    entry.writeUInt16LE(1, 4); // renk düzlemi
    entry.writeUInt16LE(32, 6); // bit derinliği
    entry.writeUInt32LE(data.length, 8);
    entry.writeUInt32LE(offset, 12);
    offset += data.length;
    entries.push(entry);
  }
  return Buffer.concat([header, ...entries, ...images.map((i) => i.data)]);
}

const files = {
  'apple-touch-icon.png': await square(180),
  'icon-192.png': await square(192),
  'icon-512.png': await square(512),
  'favicon-32.png': await rounded(32),
};
files['favicon.ico'] = ico(
  await Promise.all([16, 32, 48].map(async (size) => ({ size, data: await rounded(size) }))),
);

for (const [name, data] of Object.entries(files)) {
  writeFileSync(join(OUT, name), data);
  console.log(`icons: ${name} (${data.length} B)`);
}
