#!/usr/bin/env node
// Tasarım tokenlarından uygulama çıktılarını üretir. Node 20, bağımlılık yok.
//
//   node design/scripts/tokens.mjs           üretir; yalnızca içeriği değişen dosyalar yazılır
//   node design/scripts/tokens.mjs --check   diske yazmadan karşılaştırır; fark varsa çıkış kodu 1
//   --web                                    web sitesinin tokenlarını da üretir ya da denetler (web/src/styles/tokens.css)
//
// Girdiler
//   design/system/tokens.json   Claude Design kopyası (elle düzenlenmez). Renkler {dark, light};
//                               "{primary}" gibi değerler başka tokena takma addır.
//   design/tokens.app.json      Tasarımda olmayan mühendislik tokenları (hareket, opaklık, ikon, bileşen ölçüleri).
//
// Çıktılar
//   ios/Shared/Tokens.xcassets/<ad>.colorset/Contents.json   takma ad olmayan her renk (Xcode biçimi)
//   ios/Shared/DesignSystem/Tokens.generated.swift           Color sabitleri (.ybBg, .ybText…)
//   design/tokens.css                                        web için CSS değişkenleri
//   design/tokens.manifest.json                              üreticinin sahip olduğu colorset listesi
//   web/src/styles/tokens.css                                yalnızca --web ile: yabidi.com için aynı değişkenler;
//                                                            tema sistemi izler (prefers-color-scheme), varsayılan açık
//
// Denetimler (iki kipte de çalışır, sorun varsa çıkış kodu 1)
//   - Tokens.swift içindeki elle yazılmış YBSpace, YBRadius, YBSize değerleri tokenlarla aynı mı
//   - Adla verilen her renk (Color("…"), CategoryTint, Info.plist, widget arka planı) bir colorset'e karşılık geliyor mu
//   - components/bundle.css'in kullandığı her var(--…) tokens.css'te tanımlı mı

import { existsSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');

const PATHS = {
  design: 'design/system/tokens.json',
  app: 'design/tokens.app.json',
  manifest: 'design/tokens.manifest.json',
  css: 'design/tokens.css',
  webCss: 'web/src/styles/tokens.css',
  bundleCss: 'design/system/components/bundle.css',
  assets: 'ios/Shared/Tokens.xcassets',
  appAssets: 'ios/Yabidi/Assets.xcassets',
  swift: 'ios/Shared/DesignSystem/Tokens.generated.swift',
  tokensSwift: 'ios/Shared/DesignSystem/Tokens.swift',
  categoryTint: 'ios/Shared/Model/CategoryTint.swift',
  infoPlist: 'ios/Config/Info.plist',
  pbxproj: 'ios/Yabidi.xcodeproj/project.pbxproj',
  ios: 'ios',
};

// Bugünkü Swift adları "yb" + PascalCase(ad) kuralına uyar; uymayanlar burada.
const SWIFT_NAME_OVERRIDES = {
  'text-primary': 'ybText',
};

// Swift sabiti üretilmeyen renkler (colorset yine üretilir) ve nedeni.
const SWIFT_SKIP = {
  glass: 'yalnızca web önizleme; uygulamada sistem camı (.glassEffect) kullanılır',
};

// Swift sabitlerinin bağlı olduğu token grubu. YBSpace.s4 → space-4, YBRadius.sm → radius-sm, YBSize.controlSm → control-sm.
const SWIFT_CONSTANTS = {
  YBSpace: { group: 'spacing', token: (m) => (/^s(\d+)$/.test(m) ? `space-${m.slice(1)}` : null) },
  YBRadius: { group: 'radius', token: (m) => `radius-${kebab(m)}` },
  YBSize: { group: 'size', token: (m) => kebab(m) },
};

// MARK: - Yardımcılar

const args = process.argv.slice(2);
const unknown = args.filter((a) => !['--check', '--web'].includes(a));
if (unknown.length) fail(`bilinmeyen argüman: ${unknown.join(' ')} (kullanım: node design/scripts/tokens.mjs [--check] [--web])`);
const CHECK = args.includes('--check');
const WEB = args.includes('--web');

function fail(message) {
  console.error(`tokens: hata: ${message}`);
  process.exit(1);
}

const abs = (p) => join(ROOT, p);
const read = (p) => readFileSync(abs(p), 'utf8');

function readJSON(p) {
  try {
    return JSON.parse(read(p));
  } catch (error) {
    fail(`${p} okunamadı: ${error.message}`);
  }
}

/** surface-2 → surface2, text-primary → textPrimary, cat-green-soft → catGreenSoft */
function camel(name) {
  return name.split('-').map((part, i) => (i === 0 ? part : part.charAt(0).toUpperCase() + part.slice(1))).join('');
}

/** controlSm → control-sm, touchMin → touch-min */
function kebab(name) {
  return name.replace(/[A-Z]/g, (c) => '-' + c.toLowerCase());
}

/** Anahtar sırasından bağımsız karşılaştırma için JSON. */
function canonical(value) {
  if (Array.isArray(value)) return `[${value.map(canonical).join(',')}]`;
  if (value && typeof value === 'object') {
    return `{${Object.keys(value).sort().map((k) => `${JSON.stringify(k)}:${canonical(value[k])}`).join(',')}}`;
  }
  return JSON.stringify(value);
}

function px(value, where) {
  const m = /^(-?\d+(?:\.\d+)?)px$/.exec(String(value));
  if (!m) fail(`${where}: "px" bekleniyordu, "${value}" geldi`);
  return Number(m[1]);
}

/** #RRGGBB ya da #RRGGBBAA → bileşenler. */
function parseHex(hex, where) {
  const m = /^#([0-9a-fA-F]{6})([0-9a-fA-F]{2})?$/.exec(hex);
  if (!m) fail(`${where}: geçersiz renk "${hex}"`);
  const rgb = m[1].toUpperCase();
  return {
    red: '0x' + rgb.slice(0, 2),
    green: '0x' + rgb.slice(2, 4),
    blue: '0x' + rgb.slice(4, 6),
    alpha: m[2] ? parseInt(m[2], 16) : 255,
  };
}

function walk(dir, visit) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (['.build', '.swiftpm', 'DerivedData', 'xcuserdata', 'build'].includes(entry.name)) continue;
    const path = join(dir, entry.name);
    if (entry.isDirectory()) walk(path, visit);
    else visit(path);
  }
}

// MARK: - Tokenları oku

const design = readJSON(PATHS.design);
const app = readJSON(PATHS.app);

const themes = (design.color?.themes ?? []).map((t) => t.id);
if (!themes.includes('dark') || !themes.includes('light')) fail(`${PATHS.design}: "dark" ve "light" temaları bekleniyordu`);

/** Değer gruplarının (spacing, radius, size, shadow…) tokenları; uygulama tokenları tasarımdakilerin ardından. */
const GROUPS = ['spacing', 'radius', 'size', 'shadow', 'motion', 'opacity', 'icon'];
const groupTokens = {};
const allNames = new Map(); // ad → kaynak dosya

function register(name, source) {
  if (!/^[a-z][a-z0-9]*(-[a-z0-9]+)*$/.test(name)) fail(`${source}: "${name}" kebab-case değil`);
  if (allNames.has(name)) fail(`${source}: "${name}" zaten ${allNames.get(name)} içinde tanımlı`);
  allNames.set(name, source);
}

for (const t of design.color?.tokens ?? []) register(t.name, PATHS.design);
for (const group of GROUPS) {
  groupTokens[group] = [];
  for (const [file, source] of [[design, PATHS.design], [app, PATHS.app]]) {
    for (const t of file[group]?.tokens ?? []) {
      register(t.name, source);
      groupTokens[group].push({ ...t, source });
    }
  }
}
for (const key of Object.keys(app)) {
  if (!['name', 'version', 'meta', ...GROUPS].includes(key)) fail(`${PATHS.app}: bilinmeyen grup "${key}"`);
}

// MARK: - Renkler

const colorTokens = design.color.tokens;
const colorByName = new Map(colorTokens.map((t) => [t.name, t]));
const aliasRef = (value) => /^\{([a-z0-9-]+)\}$/.exec(value)?.[1] ?? null;

function resolveColor(name, theme, seen = []) {
  if (seen.includes(name)) fail(`renk takma adı döngüsü: ${[...seen, name].join(' → ')}`);
  const token = colorByName.get(name);
  if (!token) fail(`"${seen.at(-1)}" bilinmeyen renge başvuruyor: "${name}"`);
  const value = token.value?.[theme];
  if (typeof value !== 'string') fail(`${name}: "${theme}" teması için değer yok`);
  const ref = aliasRef(value);
  return ref ? resolveColor(ref, theme, [...seen, name]) : value;
}

/**
 * Her tema aynı tokena başvuruyorsa takma addır: colorset'i olmaz, Swift'te zincirin sonundaki colorset'i kullanır.
 * Temalar farklı yerlere başvuruyorsa ya da biri düz renkse çözülmüş değerlerle kendi colorset'i üretilir.
 */
function aliasTarget(token, seen = []) {
  const refs = themes.map((theme) => aliasRef(token.value[theme]));
  if (!refs.every((r) => r && r === refs[0])) return null;
  const next = colorByName.get(refs[0]);
  if (!next) fail(`${token.name}: bilinmeyen renk "${refs[0]}"`);
  if (seen.includes(next.name)) fail(`renk takma adı döngüsü: ${[...seen, token.name, next.name].join(' → ')}`);
  return aliasTarget(next, [...seen, token.name]) ?? next.name;
}

const colors = colorTokens.map((t) => {
  const target = aliasTarget(t);
  return {
    name: t.name,
    usage: (t.usage ?? '').replace(/\s+/g, ' ').trim(),
    alias: target,
    asset: camel(target ?? t.name),
    dark: resolveColor(t.name, 'dark'),
    light: resolveColor(t.name, 'light'),
  };
});

function colorsetJSON(color) {
  const components = (hex, theme) => {
    const c = parseHex(hex, `${color.name} (${theme})`);
    return { alpha: (c.alpha / 255).toFixed(3), red: c.red, green: c.green, blue: c.blue };
  };
  return {
    colors: [
      { color: { 'color-space': 'srgb', components: components(color.light, 'light') }, idiom: 'universal' },
      {
        appearances: [{ appearance: 'luminosity', value: 'dark' }],
        color: { 'color-space': 'srgb', components: components(color.dark, 'dark') },
        idiom: 'universal',
      },
    ],
    info: { author: 'xcode', version: 1 },
  };
}

// MARK: - Swift

function swiftName(color) {
  const name = camel(color.name);
  return SWIFT_NAME_OVERRIDES[color.name] ?? 'yb' + name.charAt(0).toUpperCase() + name.slice(1);
}

function swiftFile() {
  const lines = [
    '// Bu dosya üretildi; elle düzenleme.',
    '// Kaynak: design/system/tokens.json (Claude Design). Yeniden üretmek için: node design/scripts/tokens.mjs',
    '// Kategori renkleri (cat-*) burada yok; CategoryTint.fg ve .bg üzerinden kullanılır.',
    '',
    'import SwiftUI',
    '',
    '// MARK: - Renk tokenları',
    '// Her renk Asset Catalog\'da (Any + Dark). Kod her zaman token adını kullanır, değer yazmaz.',
    '',
    'extension ShapeStyle where Self == Color {',
  ];
  const skipped = [];
  for (const color of colors) {
    if (color.name.startsWith('cat-')) continue;
    if (SWIFT_SKIP[color.name]) {
      skipped.push(`${color.name}: ${SWIFT_SKIP[color.name]}`);
      continue;
    }
    const alias = color.alias ? ` Takma ad: \`${color.alias}\`.` : '';
    lines.push(`    /// \`${color.name}\` · ${color.usage}${alias}`);
    lines.push(`    nonisolated static var ${swiftName(color)}: Color { Color("${color.asset}") }`);
  }
  lines.push('}');
  if (skipped.length) {
    lines.push('', '// Swift sabiti olmayan renkler:');
    for (const s of skipped) lines.push(`// - ${s}`);
  }
  return lines.join('\n') + '\n';
}

// MARK: - CSS

function cssValue(token, where) {
  const v = token.value;
  if (typeof v === 'number') return String(v);
  if (typeof v === 'string') return v;
  fail(`${where}: CSS'e çevrilemeyen değer ${JSON.stringify(v)}`);
}

/** Bir temanın renkleri ve gölgeleri, blok içi satırlar olarak. */
function themedLines(theme, indent = '  ') {
  const lines = [`${indent}color-scheme: ${theme};`];
  for (const c of colors) lines.push(`${indent}--${c.name}: ${c[theme]};`);
  for (const s of groupTokens.shadow) lines.push(`${indent}--${s.name}: ${s.value[theme]};`);
  return lines;
}

/** Önizlemeler (design/system/components) için: varsayılan koyu, data-theme ile seçilir. */
function cssFile() {
  const out = [
    '/* Bu dosya üretildi; elle düzenleme.',
    '   Kaynak: design/system/tokens.json (Claude Design) ve design/tokens.app.json.',
    '   Yeniden üretmek için: node design/scripts/tokens.mjs',
    '   Tema: varsayılan koyu; data-theme="light" olan öğe ve altı açık, data-theme="dark" olan öğe ve altı koyu. */',
    '',
  ];
  out.push(':root,', '[data-theme="dark"] {', ...themedLines('dark'), '}', '');
  out.push('[data-theme="light"] {', ...themedLines('light'), '}', '');
  out.push(...rootLines());
  return out.join('\n') + '\n';
}

/** yabidi.com için: tema sistemi izler (prefers-color-scheme), varsayılan açık; data-theme yine zorlar. */
function webCssFile() {
  const out = [
    '/* Bu dosya üretildi; elle düzenleme.',
    '   Kaynak: design/system/tokens.json (Claude Design) ve design/tokens.app.json.',
    '   Yeniden üretmek için: node design/scripts/tokens.mjs --web',
    '   Tema: sistemi izler (prefers-color-scheme), varsayılan açık. data-theme="light" ya da data-theme="dark" olan',
    '   öğe ve altı o temayı zorlar. */',
    '',
  ];
  out.push(':root,', '[data-theme="light"] {', ...themedLines('light'), '}', '');
  out.push('@media (prefers-color-scheme: dark) {', '  :root:not([data-theme="light"]) {', ...themedLines('dark', '    '), '  }', '}', '');
  out.push('[data-theme="dark"] {', ...themedLines('dark'), '}', '');
  out.push(...rootLines());
  return out.join('\n') + '\n';
}

/** Temadan bağımsız tokenlar (:root): yazı tipi, tipografi, boşluk, köşe, boyut, ikon, opaklık, hareket. */
function rootLines() {
  const note = (text) => `  /* ${text.replace(/\s+/g, ' ').replace(/\*\//g, '* /').trim()} */`;
  const root = [':root {'];
  const families = design.type?.families ?? {};
  root.push(note('Yazı tipi aileleri'));
  for (const [name, stack] of Object.entries(families)) root.push(`  --font-${name}: ${stack};`);
  root.push(note('Tipografi: font kısaltması (ağırlık boyut/satır aile) ve harf aralığı'));
  for (const group of design.type?.groups ?? []) {
    for (const s of group.styles) {
      root.push(`  --type-${s.name}: ${s.fontWeight} ${s.fontSize}/${s.lineHeight} var(--font-${group.family});`);
      root.push(`  --type-${s.name}-tracking: ${s.letterSpacing};`);
    }
  }
  const titles = { spacing: 'Boşluk', radius: 'Köşe', size: 'Boyut', icon: 'İkon', opacity: 'Opaklık', motion: 'Hareket' };
  for (const group of ['spacing', 'radius', 'size', 'icon', 'opacity', 'motion']) {
    for (const [file, label] of [[design, 'tasarım'], [app, 'uygulama']]) {
      const tokens = groupTokens[group].filter((t) => t.source === (file === design ? PATHS.design : PATHS.app));
      const printable = tokens.filter((t) => typeof t.value !== 'object');
      if (!printable.length) continue;
      const text = file[group]?.note ? `${titles[group]} (${label}). ${file[group].note}` : `${titles[group]} (${label})`;
      root.push(note(text));
      for (const t of printable) root.push(`  --${t.name}: ${cssValue(t, `${group}/${t.name}`)};`);
    }
  }
  root.push('}');
  return root;
}

// MARK: - Colorset sahipliği

function colorsetDir(name) {
  return join(PATHS.assets, `${name}.colorset`);
}

function listColorsets(catalog) {
  const found = new Map(); // ad → yol
  if (!existsSync(abs(catalog))) return found;
  const scan = (dir) => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      if (!entry.isDirectory()) continue;
      const path = join(dir, entry.name);
      if (entry.name.endsWith('.colorset')) found.set(entry.name.slice(0, -'.colorset'.length), relative(ROOT, path));
      else if (!/\.(imageset|appiconset|symbolset|dataset)$/.test(entry.name)) scan(path);
    }
  };
  scan(abs(catalog));
  return found;
}

// MARK: - Planla

const plans = []; // { path, kind: 'text' | 'json' | 'delete', text?, json? }
const sections = []; // { title, problems: [] } — rapor sırası

function section(title) {
  const s = { title, detail: '', problems: [] };
  sections.push(s);
  return s;
}

const outputs = section('çıktılar');
const manifestExists = existsSync(abs(PATHS.manifest));
const manifest = manifestExists ? readJSON(PATHS.manifest) : { colorsets: [] };
const owned = new Set(manifest.colorsets ?? []);
const onDisk = listColorsets(PATHS.assets);
const generated = colors.filter((c) => !c.alias);
const nextOwned = new Set();

for (const color of generated) {
  const name = color.asset;
  const path = join(colorsetDir(name), 'Contents.json');
  const json = colorsetJSON(color);
  if (onDisk.has(name) && !owned.has(name)) {
    // Sahibi olmadığımız colorset: yalnızca tokenla birebir aynıysa devralınır.
    let current = null;
    try {
      current = JSON.parse(read(path));
    } catch {}
    if (!current || canonical(current) !== canonical(json)) {
      outputs.problems.push(`${name}.colorset elle yapılmış ve "${color.name}" tokenından farklı; dokunulmadı. ` +
        `Üreticiye devretmek için adını ${PATHS.manifest} dosyasına ekle ya da colorset'i sil.`);
      continue;
    }
  }
  nextOwned.add(name);
  plans.push({ path, kind: 'json', json });
}
for (const name of owned) {
  // Tasarımdan kaldırılan token: yalnızca üreticinin kendi colorset'i silinir.
  if (!nextOwned.has(name) && onDisk.has(name)) plans.push({ path: colorsetDir(name), kind: 'delete' });
}
const manifestText = JSON.stringify({
  note: 'design/scripts/tokens.mjs bu colorset\'leri üretir ve yönetir; elle düzenlenmez. Listede olmayan colorset\'lere dokunulmaz.',
  colorsets: [...nextOwned].sort(),
}, null, 2) + '\n';
plans.push({ path: PATHS.manifest, kind: 'text', text: manifestText });

const swiftText = swiftFile();
const cssText = cssFile();
plans.push({ path: PATHS.swift, kind: 'text', text: swiftText });
plans.push({ path: PATHS.css, kind: 'text', text: cssText });
if (WEB) plans.push({ path: PATHS.webCss, kind: 'text', text: webCssFile() });

// MARK: - Uygula ya da karşılaştır

const changed = [];
for (const plan of plans) {
  const full = abs(plan.path);
  if (plan.kind === 'delete') {
    changed.push(`${plan.path} (token kalktı, siliniyor)`);
    if (!CHECK) rmSync(full, { recursive: true, force: true });
    continue;
  }
  let same = false;
  if (existsSync(full)) {
    const current = readFileSync(full, 'utf8');
    if (plan.kind === 'json') {
      try {
        same = canonical(JSON.parse(current)) === canonical(plan.json);
      } catch {
        same = false;
      }
    } else {
      same = current === plan.text;
    }
  }
  if (same) continue;
  changed.push(plan.path);
  if (!CHECK) {
    mkdirSync(dirname(full), { recursive: true });
    // Xcode'un yazdığı biçim: 2 boşluk girinti, sonda satır sonu yok.
    writeFileSync(full, plan.kind === 'json' ? JSON.stringify(plan.json, null, 2) : plan.text);
  }
}
if (CHECK) {
  for (const p of changed) outputs.problems.push(`güncel değil: ${p}`);
  outputs.detail = `${generated.length} colorset, ${PATHS.swift}, ${PATHS.css}` + (WEB ? `, ${PATHS.webCss}` : '') +
    (changed.length ? '' : ' güncel');
} else {
  outputs.detail = changed.length ? `${changed.length} dosya yazıldı` : 'değişiklik yok';
}

// MARK: - Denetim: YBSpace / YBRadius / YBSize

const constants = section('Swift sabitleri');
const tokensSwift = existsSync(abs(PATHS.tokensSwift)) ? read(PATHS.tokensSwift) : '';
const constantSummary = [];
const unmirrored = [];
for (const [enumName, rule] of Object.entries(SWIFT_CONSTANTS)) {
  const block = new RegExp(`enum ${enumName}\\s*\\{([\\s\\S]*?)\\n\\}`).exec(tokensSwift)?.[1];
  if (!block) {
    constants.problems.push(`${PATHS.tokensSwift}: enum ${enumName} bulunamadı`);
    continue;
  }
  const tokens = new Map(groupTokens[rule.group].map((t) => [t.name, t]));
  const mirrored = new Set();
  let ok = 0;
  let total = 0;
  for (const m of block.matchAll(/static\s+let\s+(\w+)\s*:\s*CGFloat\s*=\s*(-?[\d.]+)/g)) {
    total += 1;
    const [, member, raw] = m;
    const tokenName = rule.token(member);
    const token = tokenName ? tokens.get(tokenName) : null;
    if (!token) {
      constants.problems.push(`${enumName}.${member} için "${rule.group}" grubunda token yok (beklenen ad: ${tokenName ?? '?'})`);
      continue;
    }
    mirrored.add(token.name);
    const expected = px(token.value, token.name);
    if (Number(raw) !== expected) constants.problems.push(`${enumName}.${member} = ${raw}, ama ${token.name} = ${expected}`);
    else ok += 1;
  }
  constantSummary.push(`${enumName} ${ok}/${total}`);
  for (const t of groupTokens[rule.group]) {
    if (!mirrored.has(t.name) && t.source === PATHS.design) unmirrored.push(t.name);
  }
}
constants.detail = constantSummary.join(', ') + ' tokenla aynı' + (unmirrored.length ? ` (Swift karşılığı olmayan: ${unmirrored.join(', ')})` : '');

// MARK: - Denetim: adla verilen renkler

const refs = section('adla verilen renkler');
const knownColorsets = new Set([
  ...nextOwned,
  ...[...onDisk.keys()].filter((n) => !owned.has(n)),
  ...listColorsets(PATHS.appAssets).keys(),
]);
const references = []; // { name, where }
const categoryCases = (() => {
  if (!existsSync(abs(PATHS.categoryTint))) return [];
  const body = /enum\s+CategoryTint\b[^{]*\{([\s\S]*?)\n\}/.exec(read(PATHS.categoryTint))?.[1] ?? '';
  return [...body.matchAll(/^\s*case\s+([^\n/]+)/gm)].flatMap((m) => m[1].split(',').map((s) => s.trim()).filter(Boolean));
})();
const capitalized = (s) => s.charAt(0).toUpperCase() + s.slice(1).toLowerCase(); // Swift String.capitalized (tek kelime)

walk(abs(PATHS.ios), (file) => {
  if (!file.endsWith('.swift')) return;
  const text = readFileSync(file, 'utf8');
  const where = relative(ROOT, file);
  for (const m of text.matchAll(/(?:\bColor|\bUIColor)\(\s*(?:named:\s*)?"([^"\\]+)"\s*[,)]/g)) references.push({ name: m[1], where });
  for (const m of text.matchAll(/Color\(\s*"cat"\s*\+\s*rawValue\.capitalized(\s*\+\s*"Soft")?\s*\)/g)) {
    if (!categoryCases.length) refs.problems.push(`${where}: CategoryTint durumları ${PATHS.categoryTint} içinde bulunamadı`);
    for (const c of categoryCases) {
      references.push({ name: 'cat' + capitalized(c) + (m[1] ? 'Soft' : ''), where: `${where} (CategoryTint.${c})` });
    }
  }
});
for (const m of read(PATHS.infoPlist).matchAll(/<key>UIColorName<\/key>\s*<string>([^<]+)<\/string>/g)) {
  references.push({ name: m[1], where: `${PATHS.infoPlist} UIColorName` });
}
for (const m of read(PATHS.pbxproj).matchAll(/(ASSETCATALOG_COMPILER_(?:WIDGET_BACKGROUND|GLOBAL_ACCENT)_COLOR_NAME) = "?([^";]+)"?;/g)) {
  references.push({ name: m[2], where: `${PATHS.pbxproj} ${m[1]}` });
}
const missing = references.filter((r) => !knownColorsets.has(r.name));
for (const r of missing) refs.problems.push(`${r.where}: "${r.name}" adında colorset yok`);
refs.detail = `${references.length} başvuru, ${new Set(references.map((r) => r.name)).size} farklı ad` +
  (missing.length ? '' : ', hepsi var');

// MARK: - Denetim: bundle.css değişkenleri

const vars = section('bundle.css değişkenleri');
const defined = new Set([...cssText.matchAll(/--([a-z0-9-]+)\s*:/g)].map((m) => m[1]));
const used = existsSync(abs(PATHS.bundleCss))
  ? [...new Set([...read(PATHS.bundleCss).matchAll(/var\(\s*--([a-zA-Z0-9_-]+)/g)].map((m) => m[1]))]
  : [];
const undefinedVars = used.filter((v) => !defined.has(v)).sort();
for (const v of undefinedVars) vars.problems.push(`${PATHS.bundleCss}: var(--${v}) ${PATHS.css} içinde tanımlı değil`);
vars.detail = `${used.length} değişken` + (undefinedVars.length ? '' : `, hepsi ${PATHS.css} içinde tanımlı`);

// MARK: - Rapor

const aliasCount = colors.filter((c) => c.alias).length;
const appCount = GROUPS.reduce((n, g) => n + groupTokens[g].filter((t) => t.source === PATHS.app).length, 0);
console.log(`tokens${CHECK ? ' --check' : ''}: ${colors.length} renk (${generated.length} colorset, ${aliasCount} takma ad), ` +
  `${groupTokens.spacing.length} boşluk, ${groupTokens.radius.length} köşe, ${groupTokens.size.length} boyut, ` +
  `${groupTokens.shadow.length} gölge, ${groupTokens.motion.length} hareket, ${groupTokens.opacity.length} opaklık, ` +
  `${groupTokens.icon.length} ikon (${appCount} tanesi ${PATHS.app} kaynaklı)`);
if (!CHECK) for (const p of changed) console.log(`  yazıldı: ${p}`);
if (!manifestExists && !CHECK) console.log(`  not: ${PATHS.manifest} yoktu; tokenlarla birebir aynı ${nextOwned.size} colorset devralındı`);
let problemCount = 0;
for (const s of sections) {
  console.log(`${s.problems.length ? '✗' : '✓'} ${s.title}: ${s.detail}`);
  for (const p of s.problems) console.log(`    ${p}`);
  problemCount += s.problems.length;
}
if (problemCount) {
  console.error(`tokens: ${problemCount} sorun`);
  process.exit(1);
}
console.log(CHECK ? 'tokens: fark yok' : 'tokens: tamam');
