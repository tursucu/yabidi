// yabidi.com — statik site. Çıktı dist/ (Cloudflare Pages). Ayrıntı: README.md
import { defineConfig, envField } from 'astro/config';

export default defineConfig({
  site: 'https://yabidi.com',
  // privacy.astro → /privacy.html (Cloudflare Pages /privacy olarak sunar), [locale]/index.astro → /tr/index.html.
  build: {
    format: 'preserve',
    // CSS her zaman ayrı dosya: Content-Security-Policy'de style-src 'self' yeter (public/_headers).
    inlineStylesheets: 'never',
  },
  trailingSlash: 'ignore',
  // Astro 7'nin varsayılanı 'jsx' satır sonlarındaki boşlukları siler ("Read our<a>…"); HTML kuralı korunur.
  compressHTML: true,
  // Web sitesinde istemci JavaScript'i yok; önceden yükleme betiği de eklenmesin.
  prefetch: false,
  devToolbar: { enabled: false },
  env: {
    schema: {
      // Uygulama App Store'da yayında mı? false iken rozet, bağlantı ve QR yerine "Coming soon to the App Store" görünür.
      // Cloudflare Pages › Settings › Variables: APP_STORE_LIVE=true, sonra yeniden dağıt.
      APP_STORE_LIVE: envField.boolean({ context: 'server', access: 'public', default: false }),
    },
  },
});
