// A plate of objects on an XL, for the objects card's stories and tests: a
// grid of round clips and one long bracket, the shape a plate of small parts
// takes in PrusaSlicer.
import type { DeviceFileObjects } from '../data';
import type { Device } from '../domain';
import { fakeDevice } from './fakes';

/** An outline of `sides` corners around a centre, as a slicer writes a round part. */
const around = (
  x: number,
  y: number,
  radius: number,
  sides = 8,
): { x: number; y: number }[] =>
  Array.from({ length: sides }, (_, at) => {
    const angle = (Math.PI * 2 * at) / sides + Math.PI / sides;

    return {
      x: Math.round((x + radius * Math.cos(angle)) * 100) / 100,
      y: Math.round((y + radius * Math.sin(angle)) * 100) / 100,
    };
  });

/** Fifteen clips in three rows, a knob, and a bracket at the front. */
const OBJECTS: NonNullable<DeviceFileObjects['objects']> = [
  ...Array.from({ length: 15 }, (_, at) => ({
    id: at,
    name: `flexi-arm-zip-tie-clip.stl (Instance ${String(at + 1)})`,
    outline: around(110 + (at % 5) * 32, 290 - Math.floor(at / 5) * 34, 12),
  })),
  {
    id: 15,
    name: 'knob.stl',
    outline: around(60, 250, 18, 12),
  },
  {
    id: 16,
    name: 'mounting-bracket.stl',
    outline: [
      { x: 100, y: 120 },
      { x: 240, y: 120 },
      { x: 240, y: 160 },
      { x: 100, y: 160 },
    ],
  },
];

/** The plate as the core answers for the file on the printer. */
export const PLATE: DeviceFileObjects = {
  bed: { min_x_mm: 0, min_y_mm: -9, max_x_mm: 360, max_y_mm: 351 },
  objects: OBJECTS,
};

/** The objects the printer reports, with the ids in `cancelled` skipped. */
export const liveObjects = (
  cancelled: readonly number[] = [],
  count = OBJECTS.length,
): NonNullable<NonNullable<Device['job']>['objects']> =>
  Array.from({ length: count }, (_, id) => ({
    id,
    cancelled: cancelled.includes(id),
  }));

/** An XL printing the plate, which can skip its objects. */
export const printingPlate = (
  cancelled: readonly number[] = [],
  over: Partial<Device> = {},
): Device => ({
  ...fakeDevice('xl', 'mister Bombastic'),
  model: 'XL',
  build_volume: { x_mm: 360, y_mm: 360, z_mm: 360 },
  capabilities: ['core.command.cancel_object'],
  state: { '/state': 'PRINTING' },
  job: {
    display_name: 'clips_0.2mm_PETG_XL5IS_5h56m.gcode',
    id: '8a7c3d1e-5b2f-4e9a-9c1d-0f6b7a2e4d31',
    device_job_id: '273',
    path: '/usb/CLIPS_~1.GCO',
    progress: 74,
    running: true,
    state: 'PRINTING',
    time_remaining_ms: 5_520_000,
    object_count: OBJECTS.length,
    objects: liveObjects(cancelled),
  },
  ...over,
});
