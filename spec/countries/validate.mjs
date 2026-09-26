#!/usr/bin/env node
// Ülke profillerini doğrular: spec/countries/*.json → schema.json (JSON Schema 2020-12'nin
// şemada kullanılan alt kümesi) + şemanın ifade edemediği çapraz kurallar.
// Node 20+, bağımlılık yok.
//
//   node spec/countries/validate.mjs            # klasördeki bütün profiller
//   node spec/countries/validate.mjs us.json    # yalnızca verilen dosyalar
//
// Hata varsa çıkış kodu 1. Uyarılar (normalize edilmemiş desen vb.) çıkışı etkilemez.

import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { basename, dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const dir = dirname(fileURLToPath(import.meta.url));
const schema = JSON.parse(readFileSync(join(dir, 'schema.json'), 'utf8'));

// Eşleştirme normalizasyonu (README "Eşleştirme"): API ekstre satırına ve desene aynısını uygular.
// Latin dışı harfler (Yunan, Kiril) korunur: yerel yazıyla gelen satır yerel yazılı desenle eşleşir.
const SPECIAL = { 'Ø': 'O', 'ø': 'o', 'Æ': 'AE', 'æ': 'ae', 'Œ': 'OE', 'œ': 'oe', 'Ł': 'L', 'ł': 'l', 'Đ': 'D', 'đ': 'd', 'Ð': 'D', 'ð': 'd', 'Þ': 'TH', 'þ': 'th', 'ß': 'SS', 'ẞ': 'SS', 'ı': 'I' };
export function normalize(text) {
  return text
    .normalize('NFKD')
    .replace(/\p{M}/gu, '')
    .replace(/[ØøÆæŒœŁłĐđÐðÞþßẞı]/g, (c) => SPECIAL[c])
    .toUpperCase()
    .replace(/['’‘`´]/g, '')
    .replace(/[^\p{L}\p{N}]+/gu, ' ')
    .trim();
}

const KEYWORDS = new Set([
  '$schema', '$id', '$defs', '$comment', 'title', 'description', 'examples', 'default',
  '$ref', 'type', 'enum', 'const', 'pattern', 'minLength', 'minimum', 'maximum', 'format',
  'properties', 'required', 'additionalProperties', 'propertyNames', 'minProperties',
  'items', 'minItems', 'uniqueItems', 'anyOf', 'if', 'then',
]);

function resolveRef(ref) {
  if (!ref.startsWith('#/')) throw new Error(`yalnızca yerel $ref desteklenir: ${ref}`);
  return ref.slice(2).split('/').reduce((node, key) => node[key.replace(/~1/g, '/').replace(/~0/g, '~')], schema);
}

function typeOf(v) {
  if (v === null) return 'null';
  if (Array.isArray(v)) return 'array';
  if (typeof v === 'number') return Number.isInteger(v) ? 'integer' : 'number';
  return typeof v;
}

function typeMatches(expected, v) {
  const actual = typeOf(v);
  return expected === actual || (expected === 'number' && actual === 'integer');
}

function isRealDate(s) {
  const d = new Date(`${s}T00:00:00Z`);
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

const regexCache = new Map();
function regex(p) {
  if (!regexCache.has(p)) regexCache.set(p, new RegExp(p, 'u'));
  return regexCache.get(p);
}

function check(s, v, path, errors) {
  if (s === true) return;
  if (s === false) { errors.push(`${path}: burada değer olamaz`); return; }
  for (const k of Object.keys(s)) {
    if (!KEYWORDS.has(k)) throw new Error(`şemada desteklenmeyen anahtar kelime: ${k} (validate.mjs'e ekle)`);
  }
  if (s.$ref) check(resolveRef(s.$ref), v, path, errors);
  if (s.type !== undefined) {
    const types = [].concat(s.type);
    if (!types.some((t) => typeMatches(t, v))) { errors.push(`${path}: tür ${types.join('|')} olmalı, ${typeOf(v)} geldi`); return; }
  }
  if (s.enum && !s.enum.some((e) => JSON.stringify(e) === JSON.stringify(v))) errors.push(`${path}: ${JSON.stringify(v)} izinli değil (${s.enum.join(', ')})`);
  if (s.const !== undefined && JSON.stringify(s.const) !== JSON.stringify(v)) errors.push(`${path}: ${JSON.stringify(s.const)} olmalı`);
  if (typeof v === 'string') {
    if (s.pattern && !regex(s.pattern).test(v)) errors.push(`${path}: "${v}" /${s.pattern}/ desenine uymuyor`);
    if (s.minLength !== undefined && [...v].length < s.minLength) errors.push(`${path}: en az ${s.minLength} karakter`);
    if (s.format === 'date' && !isRealDate(v)) errors.push(`${path}: geçersiz tarih ${v}`);
    if (s.format === 'uri') { try { new URL(v); } catch { errors.push(`${path}: geçersiz URL ${v}`); } }
  }
  if (typeof v === 'number' && s.minimum !== undefined && v < s.minimum) errors.push(`${path}: en az ${s.minimum}`);
  if (typeof v === 'number' && s.maximum !== undefined && v > s.maximum) errors.push(`${path}: en çok ${s.maximum}`);
  if (typeOf(v) === 'object') {
    for (const r of s.required ?? []) if (!(r in v)) errors.push(`${path}: "${r}" eksik`);
    if (s.minProperties !== undefined && Object.keys(v).length < s.minProperties) errors.push(`${path}: en az ${s.minProperties} alan`);
    for (const [k, val] of Object.entries(v)) {
      const p = `${path}.${k}`;
      if (s.propertyNames) check(s.propertyNames, k, `${p} (ad)`, errors);
      if (s.properties && k in s.properties) check(s.properties[k], val, p, errors);
      else if (s.additionalProperties === false) errors.push(`${p}: şemada olmayan alan`);
      else if (typeof s.additionalProperties === 'object') check(s.additionalProperties, val, p, errors);
    }
  }
  if (Array.isArray(v)) {
    if (s.minItems !== undefined && v.length < s.minItems) errors.push(`${path}: en az ${s.minItems} öğe`);
    if (s.uniqueItems) {
      const seen = new Set();
      v.forEach((x, i) => { const key = JSON.stringify(x); if (seen.has(key)) errors.push(`${path}[${i}]: tekrar eden öğe`); seen.add(key); });
    }
    if (s.items) v.forEach((x, i) => check(s.items, x, `${path}[${i}]`, errors));
  }
  if (s.anyOf) {
    const ok = s.anyOf.some((branch) => { const e = []; check(branch, v, path, e); return e.length === 0; });
    if (!ok) errors.push(`${path}: anyOf seçeneklerinin hiçbirine uymuyor (${JSON.stringify(v)})`);
  }
  if (s.if) {
    const e = [];
    check(s.if, v, path, e);
    if (e.length === 0 && s.then) check(s.then, v, path, errors);
  }
}

// Şemanın ifade edemediği kurallar.
function crossCheck(file, p, errors, warnings) {
  const cc = typeof p.country === 'string' ? p.country.toLowerCase() : '';
  const stem = basename(file, '.json');
  if (/^[a-z]{2}$/.test(stem) && stem !== cc) errors.push(`country "${p.country}" dosya adıyla (${stem}.json) uyuşmuyor`);

  const text = readFileSync(file, 'utf8');
  for (const [ch, name] of [[' ', 'U+00A0'], [' ', 'U+202F'], ['−', 'U+2212']]) {
    if (text.includes(ch)) errors.push(`çıplak ${name}: kaçış dizisiyle yaz (spec/README.md)`);
  }

  const unique = (list, key, label) => {
    const seen = new Map();
    (list ?? []).forEach((x, i) => {
      const k = x?.[key];
      if (k === undefined) return;
      if (seen.has(k)) errors.push(`${label}[${i}].${key}: "${k}" ${label}[${seen.get(k)}] ile aynı`);
      else seen.set(k, i);
    });
  };
  unique(p.institutions, 'id', 'institutions');
  unique(p.institutions, 'rank', 'institutions');
  unique(p.accountSubtypes, 'id', 'accountSubtypes');

  for (const [label, list] of [['institutions', p.institutions], ['accountSubtypes', p.accountSubtypes]]) {
    (list ?? []).forEach((x, i) => {
      if (typeof x?.id === 'string' && !x.id.startsWith(`${cc}.`)) errors.push(`${label}[${i}].id: "${x.id}" "${cc}." ile başlamalı`);
    });
  }

  const ranks = (p.institutions ?? []).map((x) => x.rank).filter(Number.isInteger).sort((a, b) => a - b);
  if (ranks.length && ranks.some((r, i) => r !== i + 1)) warnings.push(`institutions.rank 1..${ranks.length} arasında boşluksuz değil`);

  const mp = p.cards?.minimumPayment;
  if (mp?.floorCurrency && p.currency && mp.floorCurrency !== p.currency) warnings.push(`cards.minimumPayment.floorCurrency ${mp.floorCurrency}, profil para birimi ${p.currency}`);

  // Aynı normalize desen iki satıcıda olursa eşleşme belirsizleşir.
  const patterns = new Map();
  (p.merchants ?? []).forEach((m, i) => {
    for (const raw of [m.pattern, ...(m.aliases ?? [])]) {
      if (typeof raw !== 'string') continue;
      const n = normalize(raw);
      if (n !== raw) warnings.push(`merchants[${i}]: "${raw}" normalize biçimi "${n}"`);
      if (n.length < 2) errors.push(`merchants[${i}]: "${raw}" normalize edilince çok kısa`);
      if (patterns.has(n)) errors.push(`merchants[${i}]: "${n}" merchants[${patterns.get(n)}] ile aynı desen`);
      else patterns.set(n, i);
    }
  });

  const aliasOwner = new Map();
  (p.institutions ?? []).forEach((inst, i) => {
    for (const a of inst.aliases ?? []) {
      const n = normalize(a);
      if (aliasOwner.has(n) && aliasOwner.get(n) !== i) warnings.push(`institutions[${i}]: takma ad "${a}" institutions[${aliasOwner.get(n)}] ile ortak`);
      aliasOwner.set(n, i);
    }
  });

  const today = new Date().toISOString().slice(0, 10);
  for (const [group, list] of Object.entries(p.support ?? {})) {
    (Array.isArray(list) ? list : []).forEach((e, i) => {
      if (typeof e?.verified === 'string' && e.verified > today) errors.push(`support.${group}[${i}].verified gelecekte: ${e.verified}`);
    });
  }
  if (typeof p.asOf === 'string' && p.asOf > today) errors.push(`asOf gelecekte: ${p.asOf}`);
}

// Verilen yol çalışma klasöründe yoksa bu klasöre göre denenir: `node spec/countries/validate.mjs us.json`.
const locate = (a) => {
  const fromCwd = resolve(process.cwd(), a);
  return existsSync(fromCwd) ? fromCwd : resolve(dir, a);
};
const args = process.argv.slice(2);
const files = (args.length ? args.map(locate) : readdirSync(dir)
  .filter((f) => f.endsWith('.json') && f !== 'schema.json')
  .sort()
  .map((f) => join(dir, f)));

let failed = 0;
for (const file of files) {
  const errors = [];
  const warnings = [];
  let profile;
  try {
    profile = JSON.parse(readFileSync(file, 'utf8'));
  } catch (err) {
    console.log(`✗ ${basename(file)}: JSON okunamadı: ${err.message}`);
    failed++;
    continue;
  }
  check(schema, profile, '$', errors);
  crossCheck(file, profile, errors, warnings);
  const counts = ['institutions', 'accountSubtypes', 'merchants', 'recurring']
    .map((k) => `${k} ${Array.isArray(profile[k]) ? profile[k].length : 0}`)
    .concat(`support ${Object.values(profile.support ?? {}).flat().length}`)
    .join(', ');
  console.log(`${errors.length ? '✗' : '✓'} ${basename(file)} (${counts})`);
  for (const e of errors) console.log(`    hata: ${e}`);
  for (const w of warnings) console.log(`    uyarı: ${w}`);
  if (errors.length) failed++;
}
if (!files.length) console.log('Doğrulanacak profil yok.');
process.exit(failed ? 1 : 0);
