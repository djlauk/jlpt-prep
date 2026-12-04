import { expect, test, type Page } from '@playwright/test';
import { answerByKeyboard, position, storedEvents } from './helpers';

const MIN = 60_000;

/** The sample data has only a few questions per section: each part is short. */
async function partRange(page: Page): Promise<number> {
  return page.locator('.steps .step').count();
}

test('a full exam runs part by part by keyboard; a part ends when its time is up', async ({ page }) => {
  await page.clock.install();
  await page.goto('/#/full-exam');
  await expect(page.getByRole('table', { name: 'Parts of the exam' })).toBeVisible();
  await expect(page.getByRole('button', { name: /Start the exam/ })).toBeFocused();
  await page.keyboard.press('Enter');

  // Part 1: answer all, then end it with Enter on its last question.
  await expect(page.getByText('Part 1 of 3: Vocabulary')).toBeVisible();
  await expect(page.getByRole('timer')).toHaveText('25:00');
  const first = await partRange(page);
  for (let i = 1; i <= first; i++) {
    await answerByKeyboard(page);
    await page.keyboard.press(i < first ? 'ArrowRight' : 'Enter');
  }
  await expect(page.getByRole('heading', { name: 'Part done: Vocabulary' })).toBeVisible();
  // The pause has no time limit.
  await page.clock.fastForward(60 * MIN);
  await expect(page.getByRole('button', { name: /Start next part/ })).toBeFocused();
  await page.keyboard.press('Enter');

  // Part 2: one answer, then the clock runs out.
  await expect(page.getByText('Part 2 of 3: Grammar · Reading')).toBeVisible();
  // Numbered within the part; earlier parts are locked.
  expect((await position(page)).current).toBe(1);
  await page.keyboard.press('ArrowLeft');
  expect((await position(page)).current).toBe(1);
  await expect(page.locator('.steps .step').first()).toHaveText('1');
  await answerByKeyboard(page);
  await page.clock.fastForward(50.5 * MIN); // the part has 55 minutes
  await expect(page.getByRole('alert').filter({ hasText: 'minutes left in this part' })).toBeVisible();
  await page.clock.fastForward(5 * MIN);
  await expect(page.getByRole('heading', { name: "Time's up: Grammar · Reading" })).toBeVisible();
  await page.keyboard.press('Enter');

  // Part 3: answer all and finish.
  await expect(page.getByText('Part 3 of 3: Listening')).toBeVisible();
  const last = await partRange(page);
  for (let i = 1; i <= last; i++) {
    await answerByKeyboard(page);
    await page.keyboard.press(i < last ? 'ArrowRight' : 'Enter');
  }

  await expect(page.getByRole('heading', { name: 'Exam done!' })).toBeVisible();
  await expect(page.getByRole('table', { name: 'Estimated points' })).toBeVisible();
  await expect(page.getByText(/This is a simulation/)).toBeVisible();
  await expect(page.getByText('Saved to your progress.')).toBeVisible();
  const events = (await storedEvents(page)).filter((e) => e.mode === 'full_exam');
  expect(events.length).toBeGreaterThan(first + last);
  expect(events.every((e) => e.feedback === 'end')).toBe(true);
  expect(events.filter((e) => e.result === 'unanswered').length).toBeGreaterThan(0);
});

test('a running exam survives a reload and can be continued', async ({ page }) => {
  page.on('dialog', (d) => void d.accept());
  await page.goto('/#/full-exam');
  await expect(page.getByRole('button', { name: /Start the exam/ })).toBeFocused();
  await page.keyboard.press('Enter');
  await answerByKeyboard(page);
  await page.keyboard.press('ArrowRight');
  await page.waitForTimeout(1100); // let a clock tick pass

  await page.reload();
  await expect(page.getByRole('heading', { name: 'Your exam is still running' })).toBeVisible();
  await expect(page.getByRole('button', { name: /Continue/ })).toBeFocused();
  await page.keyboard.press('Enter');
  expect((await position(page)).current).toBe(2);
  await page.keyboard.press('ArrowLeft');
  await expect(page.locator('.options .option[aria-pressed="true"]')).toHaveCount(1);

  // Discard: the draft is gone.
  await page.keyboard.press('Escape');
  await page.getByRole('dialog', { name: 'End the whole exam?' }).getByRole('button', { name: 'Discard' }).click();
  await expect(page.getByRole('button', { name: /Start the exam/ })).toBeVisible();
  await page.reload();
  await expect(page.getByRole('button', { name: /Start the exam/ })).toBeVisible();
});
