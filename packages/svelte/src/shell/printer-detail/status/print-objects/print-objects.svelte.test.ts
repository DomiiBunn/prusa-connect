import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import type { SendOutcome } from '../../../../data';
import { expectNoViolations } from '../../../../test/axe';
import { PLATE, printingPlate } from '../../../../test/print-objects';
import type { CommandPort } from '../../types';
import PrintObjects from './print-objects.svelte';
import type { PrintLayoutSource } from './types';

const PATH = '/usb/CLIPS_~1.GCO';

const answered = (
  layout: PrintLayoutSource['layout'] = PLATE,
): PrintLayoutSource => ({
  path: PATH,
  layout,
  loading: false,
  error: undefined,
  read: vi.fn(() => Promise.resolve()),
});

const port = (
  outcome: SendOutcome = { kind: 'accepted' },
): CommandPort & { onCommand: ReturnType<typeof vi.fn> } => ({
  onCommand: vi.fn(() => Promise.resolve(outcome)),
});

const mount = async (
  over: {
    cancelled?: number[];
    layout?: PrintLayoutSource | undefined;
    commands?: CommandPort;
    verbs?: string[] | null;
  } = {},
) => {
  const commands = over.commands ?? port();
  const result = await render(PrintObjects, {
    props: {
      device: printingPlate(over.cancelled ?? [], {
        verbs: over.verbs === undefined ? null : over.verbs,
      }),
      commands,
      wireState: 'PRINTING',
      path: PATH,
      layout: 'layout' in over ? over.layout : answered(),
    },
  });

  return { ...result, commands };
};

const rowOf = (container: HTMLElement, id: number): HTMLElement => {
  const row = container.querySelector<HTMLElement>(
    `[data-object-row="${String(id)}"]`,
  );
  if (row === null) throw new Error(`no row ${String(id)}`);

  return row;
};

describe('PrintObjects', () => {
  it('names each object by the file and counts what still prints', async () => {
    const { container } = await mount({ cancelled: [3] });

    await expect
      .element(page.getByText('16 objects printing · 1 cancelled'))
      .toBeVisible();
    expect(rowOf(container, 15).textContent).toContain('knob.stl');
    expect(container.querySelectorAll('[data-object-row]')).toHaveLength(17);
  });

  it('draws every placed object on the bed, with the cancelled ones marked', async () => {
    const { container } = await mount({ cancelled: [3] });

    await expect.element(page.getByText('knob.stl')).toBeVisible();
    const shapes = container.querySelectorAll(
      '[data-slot="bed-map"] [data-object]',
    );
    expect(shapes).toHaveLength(17);
    expect(
      container
        .querySelector('[data-slot="bed-map"] [data-object="3"]')
        ?.getAttribute('data-cancelled'),
    ).toBe('true');
  });

  it('offers no way back for a cancelled object', async () => {
    const { container } = await mount({ cancelled: [3] });

    await expect.element(page.getByText('Cancelled')).toBeVisible();
    expect(rowOf(container, 3).querySelector('button')).toBeNull();
    expect(rowOf(container, 4).querySelector('button')).not.toBeNull();
  });

  it('asks before it cancels, and sends the object the person named', async () => {
    const { commands } = await mount();

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel knob.stl' }),
    );
    const dialog = page.getByRole('alertdialog');
    await expect.element(dialog).toBeVisible();
    expect(dialog.element().textContent).toContain('Cancel knob.stl?');
    expect(commands.onCommand).not.toHaveBeenCalled();

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel the object' }),
    );

    expect(commands.onCommand).toHaveBeenCalledExactlyOnceWith(
      'core.command.cancel_object',
      { id: '15' },
    );
  });

  it('sends nothing when the person backs out', async () => {
    const { commands } = await mount();

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel knob.stl' }),
    );
    await userEvent.click(page.getByRole('button', { name: 'Keep printing' }));

    await expect.element(page.getByRole('alertdialog')).not.toBeInTheDocument();
    expect(commands.onCommand).not.toHaveBeenCalled();
  });

  it('keeps the button busy until the printer reports the objects again', async () => {
    const { rerender } = await mount();

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel knob.stl' }),
    );
    await userEvent.click(
      page.getByRole('button', { name: 'Cancel the object' }),
    );

    const button = page.getByRole('button', { name: 'Cancel knob.stl' });
    await expect.element(button).toHaveAttribute('aria-busy', 'true');

    await rerender({ device: printingPlate([15]) });
    await expect
      .element(page.getByText('16 objects printing · 1 cancelled'))
      .toBeVisible();
    await expect.element(button).not.toBeInTheDocument();
  });

  it('frees the button when the printer refuses', async () => {
    await mount({
      commands: port({ kind: 'refused' }),
    });

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel knob.stl' }),
    );
    await userEvent.click(
      page.getByRole('button', { name: 'Cancel the object' }),
    );

    await expect
      .element(page.getByRole('button', { name: 'Cancel knob.stl' }))
      .not.toHaveAttribute('aria-busy', 'true');
  });

  it('lights the row of the object a pointer is on in the map, and the other way round', async () => {
    const { container } = await mount();
    await expect.element(page.getByText('knob.stl')).toBeVisible();

    const shape = container.querySelector<SVGGElement>(
      '[data-slot="bed-map"] [data-object="16"]',
    );
    if (shape === null) throw new Error('no shape');
    await userEvent.hover(shape);
    await expect
      .element(rowOf(container, 16))
      .toHaveAttribute('data-highlighted', 'true');

    await userEvent.hover(rowOf(container, 2));
    await expect
      .element(
        container.querySelector<SVGElement>(
          '[data-slot="bed-map"] [data-object="2"]',
        ),
      )
      .toHaveAttribute('data-highlighted', 'true');
  });

  it('asks to cancel an object pressed on the map', async () => {
    const { container, commands } = await mount();
    await expect.element(page.getByText('knob.stl')).toBeVisible();

    const shape = container.querySelector<SVGGElement>(
      '[data-slot="bed-map"] [data-object="16"]',
    );
    if (shape === null) throw new Error('no shape');
    await userEvent.click(shape);

    const dialog = page.getByRole('alertdialog');
    await expect.element(dialog).toBeVisible();
    expect(dialog.element().textContent).toContain(
      'Cancel mounting-bracket.stl?',
    );
    expect(commands.onCommand).not.toHaveBeenCalled();

    await userEvent.click(
      page.getByRole('button', { name: 'Cancel the object' }),
    );
    expect(commands.onCommand).toHaveBeenCalledExactlyOnceWith(
      'core.command.cancel_object',
      { id: '16' },
    );
  });

  it('takes focus to the row of a cancelled object pressed on the map', async () => {
    const { container } = await mount({ cancelled: [16] });
    await expect.element(page.getByText('knob.stl')).toBeVisible();

    const shape = container.querySelector<SVGGElement>(
      '[data-slot="bed-map"] [data-object="16"]',
    );
    if (shape === null) throw new Error('no shape');
    await userEvent.click(shape);

    expect(page.getByRole('alertdialog').query()).toBeNull();
    await expect
      .element(rowOf(container, 16))
      .toHaveAttribute('data-highlighted', 'true');
  });

  it('asks nothing for an object pressed on the map when the person may not cancel', async () => {
    const { container, commands } = await mount({ verbs: [] });
    await expect.element(page.getByText('knob.stl')).toBeVisible();

    const shape = container.querySelector<SVGGElement>(
      '[data-slot="bed-map"] [data-object="16"]',
    );
    if (shape === null) throw new Error('no shape');
    await userEvent.click(shape);

    expect(page.getByRole('alertdialog').query()).toBeNull();
    expect(commands.onCommand).not.toHaveBeenCalled();
  });

  it('says why a person may not cancel, and offers buttons that do nothing', async () => {
    const { commands } = await mount({ verbs: [] });

    await expect
      .element(page.getByRole('button', { name: 'Cancel knob.stl' }))
      .toBeDisabled();
    expect(commands.onCommand).not.toHaveBeenCalled();
  });

  it('draws the list alone when the file says nothing of where the objects lie', async () => {
    const { container } = await mount({ layout: answered({ objects: [] }) });

    await expect
      .element(
        page.getByText(
          'The file does not say where its objects are on the bed.',
        ),
      )
      .toBeVisible();
    expect(container.querySelector('[data-slot="bed-map"]')).toBeNull();
    expect(rowOf(container, 0).textContent).toContain('Object 1');
  });

  it('reads where the objects of the running file lie', async () => {
    const read = vi.fn(() => Promise.resolve());
    await mount({ layout: { ...answered(), read } });

    await expect.element(page.getByText('knob.stl')).toBeVisible();
    expect(read).toHaveBeenCalledWith(PATH);
  });

  it('has nothing axe objects to', async () => {
    const { container } = await mount({ cancelled: [3] });
    await expect.element(page.getByText('knob.stl')).toBeVisible();

    await expectNoViolations(container);
  });
});
