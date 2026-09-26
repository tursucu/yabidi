#!/usr/bin/env node
// Derlenmiş siteden tam sayfa ekran görüntüleri alır (Playwright, Chromium).
//
//   npm run build && npm run shots
//   node scripts/screenshots.mjs --dist dist-live --suffix=-live --only desktop-light,desktop-dark
//   node scripts/screenshots.mjs --pages /,/tr/,/privacy --out /tmp/shots
//
// Varsayılan: ana sayfa → screenshots/home-{desktop,mobile}-{light,dark}.png
// Hareket azaltılmış; tembel görseller önceden yüklenir; PNG kayıpsız sıkıştırılır; konsolda hata varsa çıkış
// kodu 1 (ör. CSP ihlali).
// Tarayıcı: Playwright'ın Chromium'u (npx playwright-core install chromium) ya da yüklü Google Chrome (--chrome).
import { mkdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { parseArgs } from 'node:util';
import sharp from 'sharp';
import { SCHEMES, VIEWPORTS, launch, openPage } from './browser.mjs';
import { serve } from './serve.mjs';

const { values: opts } = parseArgs({
  options: {
    dist: { type: 'string', default: 'dist' },
    out: { type: 'string', default: 'screenshots' },
    pages: { type: 'string', default: '/' },
    suffix: { type: 'string', default: '' },
    only: { type: 'string' },
    chrome: { type: 'boolean', default: false },
  },
});

/** "/" → home, "/tr/" → tr-home, "/tr/privacy" → tr-privacy */
function slug(path) {
  const parts = path.split('/').filter(Boolean);
  if (!parts.length || path.endsWith('/')) parts.push('home');
  return parts.join('-');
}

const out = resolve(opts.out);
mkdirSync(out, { recursive: true });
const server = await serve(opts.dist);
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await launch(opts.chrome);
let failed = false;
try {
  for (const path of opts.pages.split(',')) {
    for (const [device, settings] of Object.entries(VIEWPORTS)) {
      for (const scheme of SCHEMES) {
        if (opts.only && !opts.only.split(',').includes(`${device}-${scheme}`)) continue;
        const context = await browser.newContext({ ...settings, colorScheme: scheme, reducedMotion: 'reduce' });
        const { page, problems } = await openPage(context, base + path);
        const file = join(out, `${slug(path)}-${device}-${scheme}${opts.suffix}.png`);
        // Chromium'un PNG'si hızlı ama büyük; kayıpsız yeniden sıkıştırılır (yaklaşık yarısı).
        const png = await page.screenshot({ fullPage: true });
        await sharp(png).png({ compressionLevel: 9, adaptiveFiltering: true, effort: 10 }).toFile(file);
        console.log(`shots: ${file}`);
        if (problems.length) {
          failed = true;
          console.error(`  konsol hatası (${path}, ${device}, ${scheme}):\n    ${problems.join('\n    ')}`);
        }
        await context.close();
      }
    }
  }
} finally {
  await browser.close();
  server.close();
}
if (failed) process.exit(1);
