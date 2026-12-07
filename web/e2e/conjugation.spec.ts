import { expect, test, type Page } from '@playwright/test';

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

// Plain negatives of the adjectives in data/adjectives/sample-adjectives.yaml
// (ない skips the negative), typed as romaji.
const NEGATIVE: Record<string, string> = {
  高い: 'takakunai',
  大きい: 'ookikunai',
  新しい: 'atarashikunai',
  寒い: 'samukunai',
  かわいい: 'kawaikunai',
  いい: 'yokunai',
  かっこいい: 'kakkoyokunai',
  静か: 'shizukajanai',
  元気: 'gennkijanai',
  便利: 'bennrijanai',
  ハンサム: 'hannsamujanai',
  きれい: 'kireijanai',
  嫌い: 'kiraijanai',
  有名: 'yuumeijanai',
  好き: 'sukijanai',
  同じ: 'onajijanai',
};

/** The shown dictionary form, without furigana. */
async function shownWord(page: Page): Promise<string> {
  return page.locator('.word').evaluate((el) => {
    const copy = el.cloneNode(true) as HTMLElement;
    copy.querySelectorAll('rt, rp').forEach((n) => n.remove());
    return copy.textContent?.trim() ?? '';
  });
}

/** A collapsible setup section by its title, opened. */
async function openSection(page: Page, title: string) {
  const section = page.locator('details').filter({ has: page.locator('summary', { hasText: new RegExp(`^${title}`) }) });
  if (!(await section.evaluate((el) => (el as HTMLDetailsElement).open))) await section.locator('summary').click();
  return section;
}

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
  // Adjectives are off by default; sections start closed.
  await expect(page.getByRole('switch', { name: 'Verbs' })).toBeChecked();
  await expect(page.getByRole('switch', { name: 'Adjectives' })).not.toBeChecked();
  await expect(page.locator('details[open]')).toHaveCount(0);
  await expect(page.locator('summary', { hasText: /^Verbs/ })).toContainText('N5 · 10 forms');
  const verbs = await openSection(page, 'Verbs');
  await verbs.getByLabel('All N5 forms').uncheck();
  await expect(page.getByRole('button', { name: /Start drill/ })).toBeDisabled();
  await expect(page.getByText('Pick a form for verbs.')).toBeVisible();
  await verbs.getByRole('checkbox', { name: /^て-form/ }).check();
  await page.getByLabel('Questions').fill('5');
  await page.getByRole('button', { name: /Start drill/ }).click();

  const field = page.getByLabel('Your answer');
  for (let i = 0; i < 5; i++) {
    await expect(field).toBeFocused();
    const verb = await shownWord(page);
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
  await expect(card.getByRole('table', { name: 'Verbs by form' }).getByRole('cell', { name: 'て-form', exact: true })).toBeVisible();
});

test('with feedback at the end, Enter moves on without showing answers; a hint is logged', async ({ page }) => {
  await page.goto('/#/conjugation');
  const options = await openSection(page, 'Options');
  await options.getByLabel('At the end').check();
  await expect(options.locator('summary')).toContainText('Feedback: At the end');
  await page.getByLabel('Questions').fill('3');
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

test('an adjective drill runs by keyboard and is remembered', async ({ page }) => {
  await page.goto('/#/conjugation');
  // Adjectives only, in the negative. Verbs keep their choice while off.
  const verbSummary = await page.locator('summary', { hasText: /^Verbs/ }).textContent();
  await page.getByRole('switch', { name: 'Verbs' }).uncheck();
  await expect(page.getByText('Switch on verbs or adjectives.')).toBeVisible();
  await page.getByRole('switch', { name: 'Adjectives' }).check();
  const adjectives = await openSection(page, 'Adjectives');
  await adjectives.getByLabel('All N5 forms').uncheck();
  await adjectives.getByRole('checkbox', { name: /^Negative 〜くない/ }).check();
  await page.getByLabel('Questions').fill('4');
  const options = await openSection(page, 'Options');
  await options.getByLabel('After each question').check(); // an earlier test stored "at the end"
  await page.getByRole('button', { name: /Start drill/ }).click();

  const field = page.getByLabel('Your answer');
  for (let i = 0; i < 4; i++) {
    await expect(field).toBeFocused();
    const word = await shownWord(page);
    const romaji = NEGATIVE[word];
    expect(romaji, `no negative for ${word}`).toBeDefined();
    await page.keyboard.type(romaji ?? '');
    await page.keyboard.press('Enter');
    await expect(page.locator('.reveal.correct')).toBeVisible();
    await page.keyboard.press('Enter');
  }
  await expect(page.getByRole('heading', { name: 'Drill done!' })).toBeVisible();
  await expect(page.getByText('Saved to your progress.')).toBeVisible();

  const res = await page.request.get('/api/events');
  const last = ((await res.json()) as { events: DrillEvent[] }).events.slice(-4);
  expect(last.every((e) => e.mode === 'conjugation' && e.form === 'adj_negative' && e.result === 'correct')).toBe(true);

  // Progress shows the adjective forms in their own table.
  await page.goto('/#/progress');
  const card = page.getByRole('region', { name: 'Conjugation' });
  await expect(card.getByRole('table', { name: 'Adjectives by form' }).getByRole('cell', { name: 'Negative', exact: true })).toBeVisible();

  // The setup is remembered after a reload: adjectives on, verbs off with
  // their earlier choice.
  await page.goto('/#/conjugation');
  await page.getByRole('button', { name: 'Another drill' }).click();
  await page.reload();
  await expect(page.getByRole('switch', { name: 'Adjectives' })).toBeChecked();
  await expect(page.getByRole('switch', { name: 'Verbs' })).not.toBeChecked();
  await expect(page.locator('summary', { hasText: /^Adjectives/ })).toContainText('N5 · 1 forms');
  await expect(page.locator('summary', { hasText: /^Verbs/ })).toHaveText(verbSummary ?? '');
  await page.getByRole('switch', { name: 'Verbs' }).check();
  await expect(page.locator('summary', { hasText: /^Verbs/ })).toHaveText(verbSummary ?? '');
});

test('a kind without word lists is shown, switched off, with a hint', async ({ page }) => {
  await page.route('**/api/adjectives', (route) => route.fulfill({ json: { lists: [], problems: [] } }));
  await page.goto('/#/conjugation');
  const adjSwitch = page.getByRole('switch', { name: 'Adjectives' });
  await expect(adjSwitch).toBeDisabled();
  await expect(adjSwitch).not.toBeChecked();
  await expect(page.locator('.head', { hasText: /^Adjectives/ })).toContainText('No word lists found.');
  await expect(page.locator('details').filter({ hasText: /^Adjectives/ })).toHaveCount(0);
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
