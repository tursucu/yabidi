#!/usr/bin/env node
// QR kodunun telefon kamerasıyla okunabildiğini denetler (yalnızca macOS: Vision, scripts/qr-verify.swift).
//
//   npm run qr     (önce APP_STORE_LIVE=true ile dist-live/ derler)
//
// Canlı sürümün ana sayfası (İngilizce ve diğer diller, açık ve koyu tema) masaüstü genişliğinde, 1x ekranda
// açılır; ekranın görüntüsü Vision'a verilir ve QR içeriği App Store adresiyle karşılaştırılır.
import { execFileSync } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { SCHEMES, VIEWPORTS, launch, openPage } from './browser.mjs';
import { serve } from './serve.mjs';

const EXPECTED = 'https://apps.apple.com/app/id6816498040';
const dir = mkdtempSync(join(tmpdir(), 'yabidi-qr-'));
const server = await serve('dist-live');
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await launch();
let failed = 0;
try {
  for (const path of ['/', '/tr/']) {
    for (const scheme of SCHEMES) {
      const context = await browser.newContext({ ...VIEWPORTS.desktop, colorScheme: scheme });
      const { page } = await openPage(context, base + path);
      const count = await page.locator('svg.qr').count();
      const file = join(dir, `qr-${path.replace(/\W/g, '') || 'en'}-${scheme}.png`);
      await page.screenshot({ path: file });
      let out = '';
      try {
        out = execFileSync('swift', ['scripts/qr-verify.swift', file, EXPECTED], { encoding: 'utf8' });
      } catch (error) {
        out = String(error.stdout ?? error);
        failed += 1;
      }
      console.log(`${out.includes(EXPECTED) && count === 1 ? '✓' : '✗'} ${path} ${scheme}: ${count} QR · ${out.trim()}`);
      await context.close();
    }
  }
} finally {
  await browser.close();
  server.close();
}
if (failed) process.exit(1);
