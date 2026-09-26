#!/usr/bin/env node
// Paylaşım görseli (Open Graph / Twitter): public/og.png, 1200 × 630.
// primary (#2B5CF0) zemin üstünde beyaz yabidi logosu; logo design/system/assets/Logo/yabidi-logo-mono-white.svg'den.
// Görselde yazı yok: yazı tipi lisansı derdi olmaz, dile göre ayrı görsel gerekmez, başlığı platform zaten gösterir.
//
//   npm run og
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import sharp from 'sharp';

const WEB = join(dirname(fileURLToPath(import.meta.url)), '..');
const LOGO = join(WEB, '..', 'design', 'system', 'assets', 'Logo', 'yabidi-logo-mono-white.svg');
const PRIMARY = '#2B5CF0'; // tokens › primary (açık)
const W = 1200;
const H = 630;

const logo = readFileSync(LOGO, 'utf8');
const viewBox = /viewBox="([^"]+)"/.exec(logo)?.[1];
const inner = /<svg[^>]*>([\s\S]*)<\/svg>/.exec(logo)?.[1];
if (!viewBox || !inner) throw new Error(`og: ${LOGO} okunamadı`);
const [, , vbW, vbH] = viewBox.split(/\s+/).map(Number);

// Logo genişliği tuvalin yarısı; dikeyde ortada.
const logoW = 600;
const logoH = (logoW * vbH) / vbW;
const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${W}" height="${H}" viewBox="0 0 ${W} ${H}">
  <rect width="${W}" height="${H}" fill="${PRIMARY}"/>
  <svg x="${(W - logoW) / 2}" y="${(H - logoH) / 2}" width="${logoW}" height="${logoH}" viewBox="${viewBox}">${inner}</svg>
</svg>`;

const png = await sharp(Buffer.from(svg)).png({ compressionLevel: 9 }).toBuffer();
writeFileSync(join(WEB, 'public', 'og.png'), png);
console.log(`og: public/og.png (${W} × ${H}, ${png.length} B)`);
