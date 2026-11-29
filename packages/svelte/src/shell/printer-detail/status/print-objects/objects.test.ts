import { describe, expect, it } from 'vitest';

import { fakeDevice } from '../../../../test/fakes';
import {
  badgeRadiusOf,
  bedAreaOf,
  centreOf,
  gridOf,
  objectRowsOf,
  pointsOf,
} from './objects';

const SQUARE = [
  { x: 10, y: 10 },
  { x: 30, y: 10 },
  { x: 30, y: 30 },
  { x: 10, y: 30 },
];

describe('objectRowsOf', () => {
  it('draws what the printer reports, named and placed by the file', () => {
    const rows = objectRowsOf(
      [
        { id: 1, cancelled: true },
        { id: 0, cancelled: false },
      ],
      { objects: [{ id: 0, name: ' Cube ', outline: SQUARE }] },
    );

    expect(rows).toEqual([
      { id: 0, number: 1, name: 'Cube', cancelled: false, outline: SQUARE },
      {
        id: 1,
        number: 2,
        name: undefined,
        cancelled: true,
        outline: undefined,
      },
    ]);
  });

  it('leaves out an object the printer does not report, which it cannot cancel', () => {
    const rows = objectRowsOf([{ id: 0, cancelled: false }], {
      objects: [
        { id: 0, name: 'Cube', outline: SQUARE },
        { id: 7, name: 'Ghost', outline: SQUARE },
      ],
    });

    expect(rows.map((row) => row.id)).toEqual([0]);
  });

  it('draws no outline of fewer than three points', () => {
    const rows = objectRowsOf([{ id: 0, cancelled: false }], {
      objects: [{ id: 0, name: 'Line', outline: SQUARE.slice(0, 2) }],
    });

    expect(rows[0]?.outline).toBeUndefined();
  });
});

describe('bedAreaOf', () => {
  const xl = {
    ...fakeDevice('xl', 'XL'),
    build_volume: { x_mm: 360, y_mm: 360, z_mm: 360 },
  };

  it('takes the bed the file was sliced for, origin and all', () => {
    expect(
      bedAreaOf(
        [],
        {
          objects: [],
          bed: { min_x_mm: 0, min_y_mm: -9, max_x_mm: 360, max_y_mm: 351 },
        },
        xl,
      ),
    ).toEqual({ minX: 0, minY: -9, maxX: 360, maxY: 351 });
  });

  it('falls back on the printer build volume from its origin', () => {
    expect(bedAreaOf([], undefined, xl)).toEqual({
      minX: 0,
      minY: 0,
      maxX: 360,
      maxY: 360,
    });
  });

  it('grows to hold an object placed off the bed', () => {
    const rows = objectRowsOf([{ id: 0, cancelled: false }], {
      objects: [
        {
          id: 0,
          name: 'Off',
          outline: [
            { x: -5, y: 0 },
            { x: 10, y: 0 },
            { x: 10, y: 400 },
          ],
        },
      ],
    });

    expect(bedAreaOf(rows, undefined, xl)).toEqual({
      minX: -5,
      minY: 0,
      maxX: 360,
      maxY: 400,
    });
  });

  it('answers nothing when nobody says how big the bed is', () => {
    expect(bedAreaOf([], undefined, fakeDevice('p', 'P'))).toBeUndefined();
  });
});

describe('the drawing', () => {
  it('turns the depth over, so the front edge is at the bottom', () => {
    expect(pointsOf(SQUARE)).toBe('10,-10 30,-10 30,-30 10,-30');
  });

  it('puts the number at the centre of the area', () => {
    expect(centreOf(SQUARE)).toEqual({ x: 20, y: 20 });
    expect(centreOf([...SQUARE].reverse())).toEqual({ x: 20, y: 20 });
  });

  it('keeps the number inside a small object and readable on a large bed', () => {
    const area = { minX: 0, minY: 0, maxX: 360, maxY: 360 };

    expect(badgeRadiusOf(SQUARE, area)).toBeCloseTo(7.6);
    expect(
      badgeRadiusOf(
        SQUARE.map((p) => ({ x: p.x / 20, y: p.y / 20 })),
        area,
      ),
    ).toBe(6);
  });

  it('draws a grid line every step inside the area', () => {
    expect(gridOf({ minX: 0, minY: -9, maxX: 120, maxY: 100 }, 50)).toEqual({
      xs: [0, 50, 100],
      ys: [0, 50, 100],
    });
  });
});
