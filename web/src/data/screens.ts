// Uygulama ekran görüntüleri (örnek veri modu). GEÇİCİ: Türkçe görüntüler; İngilizce ekranlar gelince aynı adlarla
// değiştirilir ve `lang` güncellenir. Ayrıntı: src/assets/screens/README.md
import type { ImageMetadata } from 'astro';
import homeDark from '../assets/screens/home-dark.png';
import homeLight from '../assets/screens/home-light.png';
import transactionsDark from '../assets/screens/transactions-dark.png';
import transactionsLight from '../assets/screens/transactions-light.png';
import budgetDark from '../assets/screens/plans-budget-dark.png';
import budgetLight from '../assets/screens/plans-budget-light.png';
import goalsDark from '../assets/screens/plans-goals-dark.png';
import goalsLight from '../assets/screens/plans-goals-light.png';
import debtsDark from '../assets/screens/plans-debts-dark.png';
import debtsLight from '../assets/screens/plans-debts-light.png';
import reportDark from '../assets/screens/report-dark.png';
import reportLight from '../assets/screens/report-light.png';
import assistantDark from '../assets/screens/assistant-dark.png';
import assistantLight from '../assets/screens/assistant-light.png';

export interface Screen {
  light: ImageMetadata;
  dark: ImageMetadata;
  /** Görüntüdeki arayüzün dili. Sayfanın dilinden farklıysa sayfada küçük bir not görünür. */
  lang: string;
}

export const SCREENS = {
  home: { light: homeLight, dark: homeDark, lang: 'tr' },
  transactions: { light: transactionsLight, dark: transactionsDark, lang: 'tr' },
  'plans-budget': { light: budgetLight, dark: budgetDark, lang: 'tr' },
  'plans-goals': { light: goalsLight, dark: goalsDark, lang: 'tr' },
  'plans-debts': { light: debtsLight, dark: debtsDark, lang: 'tr' },
  report: { light: reportLight, dark: reportDark, lang: 'tr' },
  assistant: { light: assistantLight, dark: assistantDark, lang: 'tr' },
} satisfies Record<string, Screen>;

export type ScreenId = keyof typeof SCREENS;

/** Ana sayfadaki galeri sırası. */
export const GALLERY: ScreenId[] = ['transactions', 'plans-budget', 'plans-goals', 'plans-debts', 'report'];
