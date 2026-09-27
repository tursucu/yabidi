#!/usr/bin/env node
// Erişilebilirlik denetimi: axe-core (WCAG 2.0/2.1/2.2 A ve AA + en iyi uygulamalar), her sayfa, iki dil,
// masaüstü ve mobil, açık ve koyu tema. SSS cevapları açılarak denetlenir (kapalı <details> içeriği denetlenmez).
//
//   npm run build && npm run a11y
//   node scripts/a11y.mjs --report a11y.json
//
// İhlal varsa çıkış kodu 1. "incomplete" (elle bakılmalı) sonuçlar ayrıca listelenir.
import { writeFileSync } from 'node:fs';
import { parseArgs } from 'node:util';
import AxeBuilder from '@axe-core/playwright';
import { SCHEMES, VIEWPORTS, launch, openPage } from './browser.mjs';
import { serve } from './serve.mjs';

const { values: opts } = parseArgs({
  options: {
    dist: { type: 'string', default: 'dist' },
    report: { type: 'string' },
    chrome: { type: 'boolean', default: false },
  },
});

const PAGES = ['/', '/privacy', '/terms', '/support', '/delete-account', '/404'];
const LOCALES = ['', '/tr'];
const TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'];

const server = await serve(opts.dist);
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await launch(opts.chrome);
const results = [];
try {
  for (const prefix of LOCALES) {
    for (const path of PAGES) {
      const url = prefix + (path === '/' ? '/' : path);
      for (const [device, settings] of Object.entries(VIEWPORTS)) {
        for (const scheme of SCHEMES) {
          const context = await browser.newContext({ ...settings, colorScheme: scheme, reducedMotion: 'reduce' });
          const { page, problems } = await openPage(context, base + url);
          await page.evaluate(() => {
            for (const d of document.querySelectorAll('details:not(.lang)')) d.open = true;
          });
          const axe = await new AxeBuilder({ page }).withTags(TAGS).analyze();
          results.push({
            url,
            device,
            scheme,
            // 404 sayfasının kendisi 404 döner; bu beklenen bir konsol hatasıdır.
            consoleErrors: path === '/404' ? [] : problems,
            violations: axe.violations.map((v) => ({
              id: v.id,
              impact: v.impact,
              help: v.help,
              nodes: v.nodes.map((n) => n.target.join(' ')),
            })),
            incomplete: axe.incomplete.map((v) => ({ id: v.id, nodes: v.nodes.length })),
            passes: axe.passes.length,
          });
          await context.close();
        }
      }
    }
  }
} finally {
  await browser.close();
  server.close();
}

let violations = 0;
for (const r of results) {
  violations += r.violations.length + r.consoleErrors.length;
  const status = r.violations.length || r.consoleErrors.length ? '✗' : '✓';
  const incomplete = r.incomplete.map((i) => `${i.id}×${i.nodes}`).join(', ');
  console.log(
    `${status} ${r.url.padEnd(20)} ${r.device.padEnd(7)} ${r.scheme.padEnd(5)} ` +
      `ihlal ${r.violations.length}, geçen kural ${r.passes}` + (incomplete ? `, elle bak: ${incomplete}` : ''),
  );
  for (const v of r.violations) console.log(`    ${v.impact} ${v.id}: ${v.help}\n      ${v.nodes.join('\n      ')}`);
  for (const e of r.consoleErrors) console.log(`    konsol: ${e}`);
}
console.log(`a11y: ${results.length} denetim, ${violations} sorun`);
if (opts.report) writeFileSync(opts.report, JSON.stringify(results, null, 2));
if (violations) process.exit(1);
