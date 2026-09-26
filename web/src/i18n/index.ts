// Metin dosyaları: src/i18n/<dil>.json. Kaynak dil en.json; diğerleri aynı anahtarları taşır.
// Yayındaki bir dilde eksik anahtar varsa derleme durur (sessizce İngilizceye düşmez).
import en from './en.json';
import { DEFAULT_LOCALE, LOCALES, type Locale } from './locales';

export type Strings = typeof en;

const files = import.meta.glob<Record<string, unknown>>('./*.json', { eager: true, import: 'default' });

/** JSON içindeki her yaprağın yolu: "hero.title", "faq.items.0.q". "_" ile başlayan anahtarlar nottur, sayılmaz. */
function leafPaths(value: unknown, prefix = ''): string[] {
  if (Array.isArray(value)) return value.flatMap((v, i) => leafPaths(v, `${prefix}${i}.`));
  if (value && typeof value === 'object') {
    return Object.entries(value)
      .filter(([k]) => !k.startsWith('_'))
      .flatMap(([k, v]) => leafPaths(v, `${prefix}${k}.`));
  }
  return [prefix.slice(0, -1)];
}

const cache = new Map<Locale, Strings>();

/** Bir dilin metinleri. Dil dosyası yoksa ya da en.json'daki bir anahtar eksikse hata verir. */
export function useStrings(locale: Locale): Strings {
  const hit = cache.get(locale);
  if (hit) return hit;
  const data = files[`./${locale}.json`];
  if (!data) throw new Error(`i18n: src/i18n/${locale}.json bulunamadı`);
  if (!LOCALES[locale].enabled) throw new Error(`i18n: "${locale}" yayında değil (src/i18n/locales.ts)`);
  if (locale !== DEFAULT_LOCALE) {
    const have = new Set(leafPaths(data));
    const missing = leafPaths(en).filter((p) => !have.has(p));
    if (missing.length) {
      throw new Error(`i18n: ${locale}.json içinde ${missing.length} anahtar eksik: ${missing.slice(0, 12).join(', ')}`);
    }
  }
  cache.set(locale, data as Strings);
  return data as Strings;
}

/** "{year}" gibi yer tutucuları doldurur; bilinmeyen yer tutucu olduğu gibi kalır. */
export function fill(template: string, values: Record<string, string | number>): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) => (key in values ? String(values[key]) : match));
}
