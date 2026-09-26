#!/usr/bin/env node
// dist/ için küçük statik sunucu; Cloudflare Pages gibi davranır:
//   /privacy → privacy.html, /tr → /tr/ (308), /tr/ → tr/index.html, bulunamayan adres → en yakın 404.html (404 koduyla),
//   public/_headers'taki başlıklar (CSP dahil) uygulanır. Ekran görüntüsü ve erişilebilirlik betikleri bunu kullanır.
//
//   node scripts/serve.mjs [klasör=dist] [port=4329]
import { existsSync, readFileSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join, normalize, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.webp': 'image/webp',
  '.avif': 'image/avif',
  '.ico': 'image/x-icon',
  '.xml': 'application/xml; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8',
  '.webmanifest': 'application/manifest+json',
};

/** _headers dosyası: "/yol/*" satırı ve altında girintili "Ad: değer" satırları. */
function parseHeaders(file) {
  if (!existsSync(file)) return [];
  const rules = [];
  for (const line of readFileSync(file, 'utf8').split('\n')) {
    if (!line.trim() || line.trimStart().startsWith('#')) continue;
    if (!/^\s/.test(line)) {
      const pattern = new RegExp('^' + line.trim().replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*') + '$');
      rules.push({ pattern, headers: {} });
    } else if (rules.length) {
      const i = line.indexOf(':');
      rules.at(-1).headers[line.slice(0, i).trim()] = line.slice(i + 1).trim();
    }
  }
  return rules;
}

export function serve(root, port = 0) {
  const dir = resolve(root);
  const rules = parseHeaders(join(dir, '_headers'));
  const server = createServer((req, res) => {
    const url = new URL(req.url ?? '/', 'http://localhost');
    const path = decodeURIComponent(url.pathname);
    for (const rule of rules) {
      if (rule.pattern.test(path)) for (const [k, v] of Object.entries(rule.headers)) res.setHeader(k, v);
    }
    const safe = normalize(path).replace(/^(\.\.[/\\])+/, '');
    const candidates = [];
    if (safe.endsWith('/')) candidates.push(join(safe, 'index.html'));
    else candidates.push(safe, `${safe}.html`);
    for (const c of candidates) {
      const file = join(dir, c);
      if (file.startsWith(dir) && existsSync(file) && statSync(file).isFile()) {
        res.setHeader('Content-Type', TYPES[extname(file)] ?? 'application/octet-stream');
        res.end(readFileSync(file));
        return;
      }
    }
    // Klasör adresi eğik çizgisiz geldiyse yönlendir (/tr → /tr/).
    if (!safe.endsWith('/') && existsSync(join(dir, safe, 'index.html'))) {
      res.writeHead(308, { Location: `${path}/` });
      res.end();
      return;
    }
    // En yakın 404.html: /tr/yok → tr/404.html, yoksa 404.html.
    const parts = safe.split('/').filter(Boolean);
    for (let i = parts.length - 1; i >= 0; i -= 1) {
      const file = join(dir, ...parts.slice(0, i), '404.html');
      if (existsSync(file)) {
        res.writeHead(404, { 'Content-Type': TYPES['.html'] });
        res.end(readFileSync(file));
        return;
      }
    }
    res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
    res.end('404');
  });
  return new Promise((ok) => server.listen(port, '127.0.0.1', () => ok(server)));
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [root = 'dist', port = '4329'] = process.argv.slice(2);
  const server = await serve(root, Number(port));
  console.log(`serve: http://127.0.0.1:${server.address().port} (${resolve(root)})`);
}
