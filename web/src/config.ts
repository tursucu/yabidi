// Sitenin sabitleri. Derleme bayrakları astro.config.mjs › env.schema'da tanımlı.
import { APP_STORE_LIVE } from 'astro:env/server';

export const SITE = {
  name: 'yabidi',
  url: 'https://yabidi.com',
  /** App Store Connect › App Information › Apple ID. */
  appStoreId: '6816498040',
  /** Ülkesiz ürün sayfası: App Store kullanıcının ülkesine yönlendirir. QR kodu da bunu taşır. */
  appStoreUrl: 'https://apps.apple.com/app/id6816498040',
  /** false: rozet, bağlantı ve QR yok; yerine "Coming soon to the App Store". */
  appStoreLive: APP_STORE_LIVE,
  /** Google Workspace'te takma ad olarak açılacak (README › Founder TODO). */
  email: {
    support: 'support@yabidi.com',
    privacy: 'privacy@yabidi.com',
  },
  /** Hukuk metinlerinin (gizlilik politikası, kullanım koşulları; bütün diller) "Last updated" tarihi (ISO). */
  legalUpdated: '2026-09-27',
  /** Uygulamanın en düşük iOS sürümü (design/system/README.md). */
  minIOS: '26',
} as const;
