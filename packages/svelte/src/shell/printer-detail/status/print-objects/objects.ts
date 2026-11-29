// What the objects card draws, from the two places it learns about the
// objects: the printer, which says which ones it still prints, and the file,
// which says what each one is called and where it lies on the bed.
import type { DeviceFileObjects } from '../../../../data';
import type { Device } from '../../../../domain';
import { t } from '../../../../i18n';
import type { BedArea, ObjectPoint, PrintObjectRow } from './types';

/**
 * The verb the card sends, as the capability set names it. It is one way: the
 * printer skips a cancelled object for the rest of the print, so the card
 * offers nothing that brings one back.
 */
export const CANCEL_OBJECT = 'core.command.cancel_object';

/** The name a person reads an object by: the slicer's, else its number. */
export const nameOf = (row: PrintObjectRow): string =>
  row.name ?? t('printerDetailStatus.objects.unnamed', { number: row.number });

/** The objects the printer reported for the print on its bed. */
export type LiveObjects = NonNullable<NonNullable<Device['job']>['objects']>;

/**
 * One row per object the printer reported, in the order of its ids, with the
 * name and the outline the file gives that id. The printer names the objects
 * it can skip and the file may label more or fewer, so the printer's list is
 * the one drawn: an object the file labels and the printer does not report is
 * one it cannot cancel.
 */
/** A name with something in it, or undefined. */
const textOf = (name: string | undefined): string | undefined => {
  const trimmed = name?.trim();

  return trimmed === undefined || trimmed === '' ? undefined : trimmed;
};

/** The bed the printer reports, from its origin, or undefined. */
const volumeOf = (
  device: Pick<Device, 'build_volume'>,
): BedArea | undefined => {
  const volume = device.build_volume;

  return volume && volume.x_mm > 0 && volume.y_mm > 0
    ? { minX: 0, minY: 0, maxX: volume.x_mm, maxY: volume.y_mm }
    : undefined;
};

export const objectRowsOf = (
  live: LiveObjects,
  layout: DeviceFileObjects | undefined,
): PrintObjectRow[] => {
  const labelled = new Map(
    (layout?.objects ?? []).map((object) => [object.id, object]),
  );

  return [...live]
    .sort((a, b) => a.id - b.id)
    .map((object) => {
      const found = labelled.get(object.id);
      const name = textOf(found?.name) ?? textOf(object.name);
      const outline = (found?.outline ?? []).filter(
        (point) => Number.isFinite(point.x) && Number.isFinite(point.y),
      );

      return {
        id: object.id,
        number: object.id + 1,
        name,
        cancelled: object.cancelled,
        outline: outline.length >= 3 ? outline : undefined,
      };
    });
};

/**
 * The area the map draws: the bed the file was sliced for, or else the
 * printer's own build volume from its origin. Every outline is inside it, so
 * an object placed off the reported bed still shows.
 */
export const bedAreaOf = (
  rows: readonly PrintObjectRow[],
  layout: DeviceFileObjects | undefined,
  device: Pick<Device, 'build_volume'>,
): BedArea | undefined => {
  let area: BedArea | undefined = layout?.bed
    ? {
        minX: layout.bed.min_x_mm,
        minY: layout.bed.min_y_mm,
        maxX: layout.bed.max_x_mm,
        maxY: layout.bed.max_y_mm,
      }
    : volumeOf(device);

  for (const point of rows.flatMap((row) => row.outline ?? [])) {
    area = area
      ? {
          minX: Math.min(area.minX, point.x),
          minY: Math.min(area.minY, point.y),
          maxX: Math.max(area.maxX, point.x),
          maxY: Math.max(area.maxY, point.y),
        }
      : { minX: point.x, minY: point.y, maxX: point.x, maxY: point.y };
  }

  return area && area.maxX > area.minX && area.maxY > area.minY
    ? area
    : undefined;
};

/**
 * The points of one outline as an SVG `points` value. The bed's front edge is
 * drawn at the bottom, as a person standing at the printer sees it, so the
 * depth axis is turned over: the map's viewBox is in the same turned space.
 */
export const pointsOf = (outline: readonly ObjectPoint[]): string =>
  outline.map((point) => [point.x, -point.y].map(String).join(',')).join(' ');

/**
 * Where an object's number is drawn: the centre of its outline's area, which
 * sits inside any convex outline, as the slicer writes them.
 */
export const centreOf = (outline: readonly ObjectPoint[]): ObjectPoint => {
  let twiceArea = 0;
  let x = 0;
  let y = 0;
  outline.forEach((point, at) => {
    const next = outline[(at + 1) % outline.length] ?? point;
    const cross = point.x * next.y - next.x * point.y;
    twiceArea += cross;
    x += (point.x + next.x) * cross;
    y += (point.y + next.y) * cross;
  });

  if (Math.abs(twiceArea) < Number.EPSILON) {
    const count = outline.length || 1;

    return {
      x: outline.reduce((sum, point) => sum + point.x, 0) / count,
      y: outline.reduce((sum, point) => sum + point.y, 0) / count,
    };
  }

  return { x: x / (3 * twiceArea), y: y / (3 * twiceArea) };
};

/**
 * The radius an object's number is drawn in, in millimetres: what fits inside
 * the smaller side of the outline's box, and never more than the bed allows
 * for a number a person can read.
 */
export const badgeRadiusOf = (
  outline: readonly ObjectPoint[],
  area: BedArea,
): number => {
  const xs = outline.map((point) => point.x);
  const ys = outline.map((point) => point.y);
  const side = Math.min(
    Math.max(...xs) - Math.min(...xs),
    Math.max(...ys) - Math.min(...ys),
  );
  const bed = Math.max(area.maxX - area.minX, area.maxY - area.minY);

  return Math.max(bed / 60, Math.min(side * 0.38, bed / 32));
};

/** The lines of the bed's grid, one every `step` millimetres. */
export const gridOf = (
  area: BedArea,
  step: number,
): { xs: number[]; ys: number[] } => {
  const lines = (from: number, to: number): number[] => {
    const out: number[] = [];
    // `|| 0` turns the -0 a bed starting below zero rounds to into 0.
    for (let at = Math.ceil(from / step) * step || 0; at <= to; at += step) {
      out.push(at);
    }

    return out;
  };

  return { xs: lines(area.minX, area.maxX), ys: lines(area.minY, area.maxY) };
};
