import { test, expect } from '@playwright/test';

test('existing user can sign in', async ({ page }) => {
  await page.route('**/api/sessions', route => route.fulfill({ status: 200, json: { authenticated: true } }));
  await page.goto('/login');
  await page.getByLabel('Электронная почта').fill('user@example.com');
  await page.getByLabel('Пароль', { exact: true }).fill('password123');
  await page.getByRole('button', { name: 'Войти', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Вы вошли в аккаунт' })).toBeVisible();
});

test('invalid credentials do not sign in and preserve email', async ({ page }) => {
  await page.route('**/api/sessions', route => route.fulfill({ status: 401, json: { error: 'invalid credentials' } }));
  await page.goto('/login');
  await page.getByLabel('Электронная почта').fill('missing@example.com');
  await page.getByLabel('Пароль', { exact: true }).fill('wrongpassword');
  await page.getByRole('button', { name: 'Войти', exact: true }).click();
  await expect(page.locator('#login-error')).toContainText('Неверная почта или пароль');
  await expect(page.getByLabel('Электронная почта')).toHaveValue('missing@example.com');
  await expect(page.getByRole('heading', { name: 'Вы вошли в аккаунт' })).toHaveCount(0);
});

test('login form remains usable at mobile, tablet and desktop widths', async ({ page }) => {
  for (const [width, height] of [[375, 812], [768, 1024], [1440, 900]]) {
    await page.setViewportSize({ width, height });
    await page.goto('/login');
    await expect(page.getByLabel('Электронная почта')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Войти', exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
  }
});


test('home shows the current session after navigation', async ({ page }) => {
  await page.route('**/api/sessions/me', route => route.fulfill({ status: 200, json: { id: 1, email: 'user@example.com' } }));
  await page.goto('/');
  await expect(page.getByText('Вы вошли как user@example.com')).toBeVisible();
});
