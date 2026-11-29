import { describe, expect, it, vi } from 'vitest';

import { PLATE } from '../test/print-objects';
import { PrintLayout, type PrintLayoutClient } from './print-layout.svelte';
import type { DeviceFileObjects } from './services/device';

/** A client whose answers the test hands out one at a time. */
const deferredClient = () => {
  const answers: {
    path: string;
    signal: AbortSignal | undefined;
    resolve: (value: DeviceFileObjects) => void;
    reject: (reason: unknown) => void;
  }[] = [];
  const getDeviceFileObjects = vi.fn(
    (
      request: { path: { device_id: string }; query: { path: string } },
      signal?: AbortSignal,
    ) =>
      new Promise<DeviceFileObjects>((resolve, reject) => {
        answers.push({ path: request.query.path, signal, resolve, reject });
      }),
  );

  return {
    client: { getDeviceFileObjects } as unknown as PrintLayoutClient,
    getDeviceFileObjects,
    answers,
  };
};

describe('PrintLayout', () => {
  it('starts with nothing read', () => {
    const store = new PrintLayout(deferredClient().client, 'xl');

    expect(store.path).toBeUndefined();
    expect(store.layout).toBeUndefined();
    expect(store.loading).toBe(false);
    expect(store.error).toBeUndefined();
  });

  it('reads one file once, however often it is asked', async () => {
    const { client, getDeviceFileObjects, answers } = deferredClient();
    const store = new PrintLayout(client, 'xl');

    const first = store.read('/usb/CLIPS~1.GCO');
    const second = store.read('/usb/CLIPS~1.GCO');
    expect(second).toBe(first);
    expect(store.loading).toBe(true);

    answers[0]?.resolve(PLATE);
    await first;

    expect(store.layout).toBe(PLATE);
    expect(store.loading).toBe(false);
    await store.read('/usb/CLIPS~1.GCO');
    expect(getDeviceFileObjects).toHaveBeenCalledTimes(1);
    expect(getDeviceFileObjects).toHaveBeenCalledWith(
      { path: { device_id: 'xl' }, query: { path: '/usb/CLIPS~1.GCO' } },
      expect.any(AbortSignal),
    );
  });

  it('tells a file that labels nothing from one not read yet', async () => {
    const { client, answers } = deferredClient();
    const store = new PrintLayout(client, 'xl');

    const flight = store.read('/usb/PLAIN.GCO');
    expect(store.layout).toBeUndefined();
    answers[0]?.resolve({ objects: [] });
    await flight;

    expect(store.layout).toEqual({ objects: [] });
  });

  it('drops the answer about the print before when another starts', async () => {
    const { client, answers } = deferredClient();
    const store = new PrintLayout(client, 'xl');

    const before = store.read('/usb/OLD.GCO');
    const after = store.read('/usb/NEW.GCO');
    expect(answers[0]?.signal?.aborted).toBe(true);
    expect(store.path).toBe('/usb/NEW.GCO');

    answers[0]?.resolve(PLATE);
    await before;
    expect(store.layout).toBeUndefined();

    answers[1]?.resolve({ objects: [] });
    await after;
    expect(store.layout).toEqual({ objects: [] });
  });

  it('keeps the fault by its code, and asks again on the next read', async () => {
    const { client, getDeviceFileObjects, answers } = deferredClient();
    const store = new PrintLayout(client, 'xl');

    const failed = store.read('/usb/CLIPS~1.GCO');
    answers[0]?.reject(
      Object.assign(new Error('the printer did not answer'), {
        code: 'core.printer/TIMEOUT',
      }),
    );
    await failed;

    expect(store.error?.code).toBe('core.printer/TIMEOUT');
    expect(store.loading).toBe(false);
    expect(store.layout).toBeUndefined();

    void store.read('/usb/CLIPS~1.GCO');
    expect(getDeviceFileObjects).toHaveBeenCalledTimes(2);
    expect(store.error).toBeUndefined();
  });
});
