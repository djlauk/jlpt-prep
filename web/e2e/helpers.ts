import { expect, type Page } from '@playwright/test';

/** "Question 3 of 7" in the run bar. */
export async function position(page: Page): Promise<{ current: number; total: number }> {
  const text = (await page.locator('.run .progress').textContent()) ?? '';
  const m = /(\d+)\D+(\d+)/.exec(text);
  if (!m) throw new Error(`no position in "${text}"`);
  return { current: Number(m[1]), total: Number(m[2]) };
}

/** Answers the current question by keyboard: option 1, or all tokens in display order. */
export async function answerByKeyboard(page: Page) {
  const tokens = page.locator('.pool .token');
  const n = await tokens.count();
  if (n === 0) {
    await page.keyboard.press('1');
    await expect(page.locator('.options .option[aria-pressed="true"]')).toHaveCount(1);
    return;
  }
  for (let i = 1; i <= n; i++) await page.keyboard.press(String(i));
}

/** Events the server has stored. */
export async function storedEvents(page: Page): Promise<{ mode: string; feedback: string; session: string; result: string }[]> {
  const res = await page.request.get('/api/events');
  expect(res.ok()).toBe(true);
  return ((await res.json()) as { events: { mode: string; feedback: string; session: string; result: string }[] }).events;
}
