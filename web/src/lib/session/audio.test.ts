import { describe, expect, it } from 'vitest';
import { playerControls, startsPlay, type PlayerState } from './audio';

const fresh: PlayerState = { paused: true, atStart: true, ended: false };
const playing: PlayerState = { paused: false, atStart: false, ended: false };
const pausedMid: PlayerState = { paused: true, atStart: false, ended: false };
const ended: PlayerState = { paused: true, atStart: false, ended: true };

describe('startsPlay', () => {
  it('counts a start from the beginning and after the end', () => {
    expect(startsPlay('toggle', fresh)).toBe(true);
    expect(startsPlay('toggle', ended)).toBe(true);
  });

  it('does not count pause or resume', () => {
    expect(startsPlay('toggle', playing)).toBe(false);
    expect(startsPlay('toggle', pausedMid)).toBe(false);
  });

  it('always counts a restart', () => {
    for (const s of [fresh, playing, pausedMid, ended]) expect(startsPlay('restart', s)).toBe(true);
  });
});

describe('playerControls', () => {
  it('allows everything while plays are left or without a limit', () => {
    for (const s of [fresh, playing, pausedMid, ended]) {
      expect(playerControls(null, s)).toEqual({ toggle: true, restart: true });
      expect(playerControls(1, s)).toEqual({ toggle: true, restart: true });
    }
  });

  it('allows only pause and resume of the last play', () => {
    expect(playerControls(0, playing)).toEqual({ toggle: true, restart: false });
    expect(playerControls(0, pausedMid)).toEqual({ toggle: true, restart: false });
    expect(playerControls(0, ended)).toEqual({ toggle: false, restart: false });
    expect(playerControls(0, fresh)).toEqual({ toggle: false, restart: false });
  });
});
