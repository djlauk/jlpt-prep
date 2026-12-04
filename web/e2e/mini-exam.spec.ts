import { expect, test } from '@playwright/test';
import { answerByKeyboard, position, storedEvents } from './helpers';

test('a mini exam runs entirely by keyboard, shows nothing before the end, and is logged', async ({ page }) => {
  await page.goto('/#/mini-exam');
  const start = page.getByRole('button', { name: /Start mini exam/ });
  await expect(start).toBeFocused();
  await page.keyboard.press('Enter');

  const { total } = await position(page);
  expect(total).toBeGreaterThan(1);
  for (let i = 1; i <= total; i++) {
    await answerByKeyboard(page);
    // No feedback during the exam.
    await expect(page.locator('.reveal')).toHaveCount(0);
    await expect(page.locator('.option.correct, .option.wrong')).toHaveCount(0);
    await page.keyboard.press(i < total ? 'ArrowRight' : 'Enter');
  }

  // Section aggregates first, the answers only on request.
  await expect(page.getByRole('heading', { name: 'Mini exam done!' })).toBeVisible();
  await expect(page.getByRole('table', { name: 'Results by section' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Your answers' })).toHaveCount(0);
  await page.getByRole('button', { name: 'Show answers' }).click();
  await expect(page.getByRole('heading', { name: 'Your answers' })).toBeVisible();

  await expect(page.getByText('Saved to your progress.')).toBeVisible();
  const exam = (await storedEvents(page)).filter((e) => e.mode === 'mini_exam');
  expect(exam).toHaveLength(total);
  expect(exam.every((e) => e.feedback === 'end' && e.result !== 'unanswered')).toBe(true);
});

test('audio plays stop at the limit, counted per audio file', async ({ page }) => {
  await page.goto('/#/mini-exam');
  await expect(page.getByRole('button', { name: /Start mini exam/ })).toBeFocused();
  await page.keyboard.press('Enter');

  // Go to the first listening question.
  const { total } = await position(page);
  for (let i = 1; i < total && !(await page.locator('.run .section', { hasText: 'Listening' }).count()); i++) {
    await page.keyboard.press('ArrowRight');
  }
  await expect(page.locator('.run .section')).toHaveText('Listening');

  const plays = page.locator('.player .plays');
  const restart = page.getByRole('button', { name: /From start/ });
  await expect(plays).toHaveText('2 plays left');
  await page.keyboard.press('r');
  await expect(plays).toHaveText('1 play left');
  await page.keyboard.press('r');
  await expect(plays).toHaveText('No plays left');
  await expect(restart).toBeDisabled();
  await page.keyboard.press('r');
  await expect(plays).toHaveText('No plays left');

  // The next question of the same group shares the audio and its count.
  await page.keyboard.press('ArrowRight');
  if (await page.locator('.run .section', { hasText: 'Listening' }).count()) {
    await expect(plays).toHaveText('No plays left');
  }

  // End by keyboard: Esc, then Discard (third button).
  await page.keyboard.press('Escape');
  const dialog = page.getByRole('dialog', { name: 'End this mini exam?' });
  await expect(dialog).toBeVisible();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await expect(dialog.getByRole('button', { name: 'Discard' })).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('button', { name: /Start mini exam/ })).toBeVisible();
});

test('the setup remembers the last composition and resets to standard', async ({ page }) => {
  await page.goto('/#/mini-exam');
  const vocabulary = page.getByRole('spinbutton', { name: 'Vocabulary' });
  await vocabulary.fill('1');
  await page.getByRole('button', { name: 'Move Grammar up' }).click();
  await page.getByRole('button', { name: /Start mini exam/ }).click();
  await expect(page.locator('.run')).toBeVisible();

  // Discard, then reload: the stored setup is preset.
  await page.keyboard.press('Escape');
  await page.getByRole('dialog').getByRole('button', { name: 'Discard' }).click();
  await page.reload();
  await expect(page.getByRole('spinbutton', { name: 'Vocabulary' })).toHaveValue('1');
  const names = page.locator('.sections .name');
  await expect(names).toHaveText(['Grammar', 'Vocabulary', 'Reading', 'Listening']);

  await page.getByRole('button', { name: 'Reset to standard' }).click();
  await expect(page.getByRole('spinbutton', { name: 'Vocabulary' })).toHaveValue('8');
  await expect(names).toHaveText(['Vocabulary', 'Grammar', 'Reading', 'Listening']);
  await expect(page.getByRole('button', { name: 'Reset to standard' })).toBeDisabled();
});
