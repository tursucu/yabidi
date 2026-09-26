// /sitemap.xml: yayındaki her dilde her sayfa, hreflang seçenekleriyle. Çevrilmemiş hukuk sayfaları
// (kanonik adresi İngilizce olanlar) listelenmez. robots.txt bu dosyayı gösterir.
import type { APIRoute } from 'astro';
import { ENABLED_LOCALES } from '../i18n/locales';
import { PAGES, absoluteUrl, alternatesFor, isTranslated, pagePath, type PageId } from '../i18n/routes';

const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;');

export const GET: APIRoute = () => {
  const entries: string[] = [];
  for (const page of Object.keys(PAGES) as PageId[]) {
    const alternates = alternatesFor(page);
    for (const locale of ENABLED_LOCALES) {
      if (!isTranslated(locale, page)) continue;
      const lines = [`    <loc>${escape(absoluteUrl(pagePath(locale, page)))}</loc>`];
      for (const a of alternates) {
        lines.push(`    <xhtml:link rel="alternate" hreflang="${a.hreflang}" href="${escape(a.href)}"/>`);
      }
      entries.push(`  <url>\n${lines.join('\n')}\n  </url>`);
    }
  }
  const body = [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">',
    ...entries,
    '</urlset>',
    '',
  ].join('\n');
  return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8' } });
};
