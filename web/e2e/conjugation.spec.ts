import { expect, test } from '@playwright/test';

// て-forms of the N5 verbs in data/verbs/sample-verbs.yaml, typed as romaji.
const TE: Record<string, string> = {
  食べる: 'tabete',
  見る: 'mite',
  起きる: 'okite',
  くれる: 'kurete',
  買う: 'katte',
  書く: 'kaite',
  泳ぐ: 'oyoide',
  話す: 'hanashite',
  待つ: 'matte',
  死ぬ: 'shinde',
  遊ぶ: 'asonde',
  読む: 'yonde',
  帰る: 'kaette',
  わかる: 'wakatte',
  行く: 'itte',
  ある: 'atte',
  する: 'shite',
  勉強する: 'benkyoushite',
  来る: 'kite',
  持って来る: 'mottekite',
};

interface DrillEvent {
  mode: string;
  result: string;
  form?: string;
  typed?: string;
  hint?: boolean;
  section: string;
}

test('a conjugation drill runs by keyboard with romaji input and is logged', async ({ page }) => {
  await page.goto('/#/conjugation');
  await expect(page.getByRole('heading', { name: 'Conjugation drill' })).toBeVisible();

  // N5 verbs (the default), only the て-form, 5 items, feedback after each.
  // Adjectives are off by default.
  const verbs = page.getByRole('group', { name: 'Verbs' });
  const adjectives = page.getByRole('group', { name: 'Adjectives' });
  await expect(adjectives.getByLabel('All N5 forms')).not.toBeChecked();
  await expect(adjectives.getByRole('checkbox', { name: /^Before a noun/ })).not.toBeChecked();
  await verbs.getByLabel('All N5 forms').uncheck();
  await verbs.getByRole('checkbox', { name: /^て-form/ }).check();
  await page.getByLabel('Items').fill('5');
  await page.getByRole('button', { name: /Start drill/ }).click();

  const field = page.getByLabel('Your answer');
  for (let i = 0; i < 5; i++) {
    await expect(field).toBeFocused();
    const verb = await page.locator('.verb').evaluate((el) => {
      const copy = el.cloneNode(true) as HTMLElement;
      copy.querySelectorAll('rt, rp').forEach((n) => n.remove());
      return copy.textContent?.trim() ?? '';
    });
    const romaji = TE[verb];
    expect(romaji, `no て-form for ${verb}`).toBeDefined();
    await page.keyboard.type(romaji ?? '');
    await expect(field).not.toHaveValue(/[a-z]/); // converted while typing
    await page.keyboard.press('Enter');
    await expect(page.locator('.reveal.correct')).toBeVisible();
    await expect(field).toBeHidden(); // the answer replaces the field
    await page.keyboard.press('Enter');
  }

  await expect(page.getByRole('heading', { name: 'Drill done!' })).toBeVisible();
  await expect(page.getByText('Saved to your progress.')).toBeVisible();

  const res = await page.request.get('/api/events');
  const all = ((await res.json()) as { events: DrillEvent[] }).events;
  const drill = all.filter((e) => e.mode === 'conjugation');
  expect(drill).toHaveLength(5);
  expect(drill.every((e) => e.result === 'correct' && e.form === 'te' && e.section === 'conjugation')).toBe(true);
  expect(drill.every((e) => /^[\p{Script=Hiragana}\p{Script=Han}]+$/u.test(e.typed ?? ''))).toBe(true);

  // Progress shows the drill in its own block, not in the sections.
  await page.goto('/#/progress');
  const card = page.getByRole('region', { name: 'Conjugation' });
  await expect(card).toBeVisible();
  await expect(card.getByRole('table', { name: 'Conjugation by form' }).getByRole('cell', { name: 'て-form', exact: true })).toBeVisible();
});

test('with feedback at the end, Enter moves on without showing answers; a hint is logged', async ({ page }) => {
  await page.goto('/#/conjugation');
  await page.getByLabel('At the end').check();
  await page.getByLabel('Items').fill('3');
  await page.getByRole('button', { name: /Start drill/ }).click();

  const field = page.getByLabel('Your answer');
  for (let i = 0; i < 3; i++) {
    await expect(field).toBeFocused();
    await expect(page.locator('.reveal')).toHaveCount(0);
    await expect(page.locator('.pattern')).toHaveCount(0); // the pattern only on request
    if (i === 0) {
      await page.getByRole('button', { name: 'Show pattern' }).click();
      await expect(page.locator('.pattern')).toBeVisible();
      await expect(field).toBeFocused();
    }
    await page.keyboard.press('Enter'); // empty: I don't know
  }

  await expect(page.getByRole('heading', { name: 'Drill done!' })).toBeVisible();
  await expect(page.getByText('Saved to your progress.')).toBeVisible();
  const res = await page.request.get('/api/events');
  const last = ((await res.json()) as { events: DrillEvent[] }).events.slice(-3);
  expect(last.every((e) => e.mode === 'conjugation' && e.result === 'unknown' && e.typed === undefined)).toBe(true);
  expect(last.map((e) => e.hint)).toEqual([true, undefined, undefined]);
});

test('Esc offers to end the drill; discard writes nothing', async ({ page }) => {
  const before = async () => ((await (await page.request.get('/api/events')).json()) as { events: unknown[] }).events.length;
  const count = await before();
  await page.goto('/#/conjugation');
  await page.getByRole('button', { name: /Start drill/ }).click();
  await expect(page.getByLabel('Your answer')).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog', { name: 'End this drill?' })).toBeVisible();
  await page.getByRole('button', { name: 'Discard' }).click();
  await expect(page.getByRole('button', { name: /Start drill/ })).toBeVisible();
  expect(await before()).toBe(count);
});
