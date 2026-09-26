// Dil listesi. İngilizce kökte (/), diğerleri /<kod>/ altında.
// Yeni dil: src/i18n/<kod>.json'u en.json'dan çevir, burada enabled: true yap. Sayfalar src/pages/[locale]/ altında
// kendiliğinden üretilir; eksik anahtar varsa derleme durur (src/i18n/index.ts).

export const DEFAULT_LOCALE = 'en';

export interface LocaleInfo {
  /** Dil seçicide görünen ad, kendi dilinde. */
  label: string;
  /** <html lang> ve hreflang. */
  lang: string;
  /** og:locale */
  ogLocale: string;
  /** Apple'ın yerelleştirilmiş "Download on the App Store" rozeti: public/badges/app-store-black-<badge>.svg */
  badge: string;
  /** Sitede yayında mı? false olan dil derlenmez. */
  enabled: boolean;
}

export const LOCALES = {
  en: { label: 'English', lang: 'en', ogLocale: 'en_US', badge: 'en-us', enabled: true },
  tr: { label: 'Türkçe', lang: 'tr', ogLocale: 'tr_TR', badge: 'tr-tr', enabled: true },
  // Sıra docs/decisions/markets-and-localization.md › Diller. Metinler gelince enabled: true.
  fr: { label: 'Français', lang: 'fr', ogLocale: 'fr_FR', badge: 'fr-fr', enabled: false },
  de: { label: 'Deutsch', lang: 'de', ogLocale: 'de_DE', badge: 'de-de', enabled: false },
  es: { label: 'Español', lang: 'es', ogLocale: 'es_ES', badge: 'es-es', enabled: false },
  it: { label: 'Italiano', lang: 'it', ogLocale: 'it_IT', badge: 'it-it', enabled: false },
  nl: { label: 'Nederlands', lang: 'nl', ogLocale: 'nl_NL', badge: 'nl-nl', enabled: false },
} satisfies Record<string, LocaleInfo>;

export type Locale = keyof typeof LOCALES;

export const ENABLED_LOCALES = (Object.keys(LOCALES) as Locale[]).filter((l) => LOCALES[l].enabled);

/** Kök dışındaki diller: src/pages/[locale]/ bunlardan üretilir. */
export const PREFIXED_LOCALES = ENABLED_LOCALES.filter((l) => l !== DEFAULT_LOCALE);

export function isLocale(value: string | undefined): value is Locale {
  return value !== undefined && value in LOCALES;
}
