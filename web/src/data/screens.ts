// Uygulama ekran görüntüleri (örnek veri modu), sayfanın diline göre: Türkçe sayfa Türkçe arayüzü ve Türkiye örnek
// verisini, diğer diller İngilizce arayüzü ve ABD örnek verisini gösterir. Görüntüler src/assets/screens/<dil>/
// klasörlerinde; klasör adı görüntüdeki arayüzün dilidir. Ayrıntı ve yeniden üretme: src/assets/screens/README.md
import type { ImageMetadata } from 'astro';

const FILES = import.meta.glob<ImageMetadata>('../assets/screens/*/*.png', { eager: true, import: 'default' });

export type ScreenId = 'home' | 'transactions' | 'plans-budget' | 'plans-goals' | 'plans-debts' | 'report' | 'assistant';

export interface Screen {
  light: ImageMetadata;
  dark: ImageMetadata;
  /** Görüntüdeki arayüzün dili. Sayfanın dilinden farklıysa sayfada küçük bir not görünür. */
  lang: string;
}

/** Görüntü setleri (klasör adları). Setten farklı dildeki sayfalar İngilizce seti gösterir. */
const SETS = ['en', 'tr'];

function image(set: string, id: ScreenId, theme: 'light' | 'dark'): ImageMetadata {
  const file = FILES[`../assets/screens/${set}/${id}-${theme}.png`];
  if (!file) throw new Error(`Ekran görüntüsü yok: src/assets/screens/${set}/${id}-${theme}.png`);
  return file;
}

/** Sayfa dili (`LOCALES[locale].lang`) için ekran görüntüsü. */
export function screenFor(lang: string, id: ScreenId): Screen {
  const set = SETS.includes(lang) ? lang : 'en';
  return { light: image(set, id, 'light'), dark: image(set, id, 'dark'), lang: set };
}

/** Ana sayfadaki galeri sırası. */
export const GALLERY: ScreenId[] = ['transactions', 'plans-budget', 'plans-goals', 'plans-debts', 'report'];
