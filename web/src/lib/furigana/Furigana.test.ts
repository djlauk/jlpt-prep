import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Furigana from './Furigana.svelte';

// Strip Svelte's hydration comments.
const html = (props: { text: string; show?: boolean }) => render(Furigana, { props }).body.replace(/<!--.*?-->/g, '');

describe('Furigana', () => {
  it('renders ruby with lang="ja"', () => {
    expect(html({ text: '食[た]べる' })).toBe('<ruby lang="ja">食<rp>(</rp><rt>た</rt><rp>)</rp></ruby>べる');
  });

  it('hides readings when show is false', () => {
    expect(html({ text: '日本語[にほんご]です', show: false })).toBe('日本語です');
  });

  it('escapes markup in text', () => {
    expect(html({ text: '<b>漢字[かんじ]</b>' })).toBe(
      '&lt;b>' + '<ruby lang="ja">漢字<rp>(</rp><rt>かんじ</rt><rp>)</rp></ruby>' + '&lt;/b>',
    );
  });
});
