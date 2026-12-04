import { expect, test } from '@playwright/test';
import { position, storedEvents } from './helpers';

test('a sprint runs entirely by keyboard and is logged', async ({ page }) => {
  await page.goto('/#/sprint');
  const start = page.getByRole('button', { name: /Start sprint/ });
  await expect(start).toBeFocused();
  await page.keyboard.press('Enter');

  const { total } = await position(page);
  for (let i = 1; i <= total; i++) {
    // "I don't know" locks the answer with immediate feedback and shows it.
    await page.keyboard.press('0');
    await expect(page.locator('.reveal')).toBeVisible();
    await page.keyboard.press('Enter');
  }

  await expect(page.getByRole('heading', { name: 'Sprint done!' })).toBeVisible();
  await expect(page.getByText('Saved to your progress.')).toBeVisible();
  const sprint = (await storedEvents(page)).filter((e) => e.mode === 'sprint');
  expect(sprint).toHaveLength(total);
  expect(sprint.every((e) => e.result === 'unknown' && e.feedback === 'immediate')).toBe(true);
});
