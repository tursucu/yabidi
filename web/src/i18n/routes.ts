// Sayfa adresleri. İngilizce kökte; diğer diller /<dil>/ önekiyle.
import { SITE } from '../config';
import { DEFAULT_LOCALE, ENABLED_LOCALES, LOCALES, type Locale } from './locales';

export const PAGES = {
  home: '/',
  privacy: '/privacy',
  terms: '/terms',
  support: '/support',
  deleteAccount: '/delete-account',
} as const;

export type PageId = keyof typeof PAGES;

/**
 * Hukuk metinlerinin çevrildiği diller (src/content/legal/<dil>/). Çevrilmiş dilde sayfa kendi metnini gösterir, kanonik
 * adresi kendisidir, hreflang ve site haritasına girer. Çevrilmemiş dilde sayfa İngilizce metni gösterir, kanonik adres
 * İngilizcedir.
 */
export const LEGAL_TRANSLATIONS: Record<'privacy' | 'terms', Locale[]> = {
  privacy: ['en', 'tr'],
  terms: ['en', 'tr'],
};

export function pagePath(locale: Locale, page: PageId, hash?: string): string {
  const path = PAGES[page];
  const localized = locale === DEFAULT_LOCALE ? path : path === '/' ? `/${locale}/` : `/${locale}${path}`;
  return hash ? `${localized}#${hash}` : localized;
}

export function absoluteUrl(path: string): string {
  return new URL(path, SITE.url).href;
}

/** Bir sayfanın içeriği bu dilde gerçekten var mı (hukuk metinleri için çeviri durumu)? */
export function isTranslated(locale: Locale, page: PageId): boolean {
  if (page === 'privacy' || page === 'terms') return LEGAL_TRANSLATIONS[page].includes(locale);
  return true;
}

/** hreflang seçenekleri: sayfanın gerçekten çevrildiği yayındaki diller ve x-default (İngilizce). */
export function alternatesFor(page: PageId): { hreflang: string; href: string }[] {
  const list = ENABLED_LOCALES.filter((l) => isTranslated(l, page)).map((l) => ({
    hreflang: LOCALES[l].lang,
    href: absoluteUrl(pagePath(l, page)),
  }));
  if (list.length < 2) return [];
  return [...list, { hreflang: 'x-default', href: absoluteUrl(pagePath(DEFAULT_LOCALE, page)) }];
}
