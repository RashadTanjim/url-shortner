import { expect, test } from '@playwright/test';

test('shorten URL flow renders response', async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.setItem('url_shortener_api_key', 'demo-key');
  });

  await page.route('**/api/v1/urls', async (route) => {
    await route.fulfill({
      status: 201,
      contentType: 'application/json',
      body: JSON.stringify({
        shortCode: 'abc123',
        shortUrl: 'https://sho.rt/abc123',
        originalUrl: 'https://example.com/very/long/path',
        createdAt: Math.floor(Date.now() / 1000),
        clickCount: 0,
        isActive: true,
        oneTime: false,
        riskScore: 5,
        requiresAuth: false,
      }),
    });
  });

  await page.goto('/');
  await page.getByPlaceholder('https://example.com/very/long/path').fill('https://example.com/very/long/path');
  await page.getByRole('button', { name: 'Shorten URL' }).click();

  await expect(page.getByText('https://sho.rt/abc123')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Copy URL' })).toBeVisible();
});
