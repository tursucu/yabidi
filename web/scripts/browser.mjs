// Ekran görüntüsü ve erişilebilirlik betiklerinin ortak tarayıcı ayarları (Playwright, Chromium).
import { chromium } from 'playwright-core';

/** Masaüstü 1440 × 900 (1x); mobil 375 × 812 (2x, dokunmatik, iPhone genişliği). */
export const VIEWPORTS = {
  desktop: { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 },
  mobile: { viewport: { width: 375, height: 812 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true },
};

export const SCHEMES = ['light', 'dark'];

/** Playwright'ın Chromium'u; bulunamazsa yüklü Google Chrome. */
export async function launch(useChrome = false) {
  if (useChrome) return chromium.launch({ channel: 'chrome' });
  try {
    return await chromium.launch();
  } catch {
    return chromium.launch({ channel: 'chrome' });
  }
}

/** Sayfayı açar, tembel görselleri yükletir, konsol hatalarını toplar. */
export async function openPage(context, url) {
  const page = await context.newPage();
  const problems = [];
  page.on('console', (m) => m.type() === 'error' && problems.push(m.text()));
  page.on('pageerror', (e) => problems.push(String(e)));
  const response = await page.goto(url, { waitUntil: 'networkidle' });
  await page.evaluate(async () => {
    for (const img of document.querySelectorAll('img[loading="lazy"]')) img.loading = 'eager';
    await Promise.all([...document.images].map((img) => (img.complete ? null : img.decode().catch(() => null))));
  });
  await page.waitForLoadState('networkidle');
  return { page, problems, status: response?.status() ?? 0 };
}
