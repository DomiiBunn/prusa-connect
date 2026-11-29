<!--
  The objects of the print on the bed, and the one thing a person can do to
  each: stop printing it. That cannot be taken back.

  The printer says which objects it can skip and which it skips. The file
  says what each is called and where it lies, and the core reads that out of
  the file through the printer. Either can be missing, and each missing part
  has its own sentence: a file that labels no outlines, an answer that did
  not come, and one still on its way.
-->
<script lang="ts">
  import { describeFault, t } from '../../../../i18n';
  import { projectCommand } from '../../../../domain';
  import {
    Card,
    CardContent,
    ConfirmDialog,
    Skeleton,
  } from '../../../../primitives';
  import { refusalText } from '../../controls/machine-controls';
  import BedMap from './bed-map.svelte';
  import ObjectList from './object-list.svelte';
  import { bedAreaOf, CANCEL_OBJECT, nameOf, objectRowsOf } from './objects';
  import type { PrintObjectRow, PrintObjectsProps } from './types';

  let { device, commands, wireState, path, layout }: PrintObjectsProps =
    $props();

  const live = $derived(device.job?.objects ?? []);
  // An answer about another file, such as the print before this one, is no
  // answer about this one.
  const found = $derived(
    layout !== undefined && path !== undefined && layout.path === path
      ? layout.layout
      : undefined,
  );
  const rows = $derived(objectRowsOf(live, found));
  const area = $derived(bedAreaOf(rows, found, device));
  const mapped = $derived(
    area !== undefined && rows.some((row) => row.outline !== undefined),
  );
  const reading = $derived(
    layout !== undefined && found === undefined && layout.error === undefined,
  );
  const fault = $derived(
    layout?.error === undefined || layout.path !== path
      ? undefined
      : describeFault(layout.error),
  );

  const printing = $derived(rows.filter((row) => !row.cancelled).length);
  const cancelled = $derived(rows.length - printing);
  const summary = $derived(
    [
      t('printerDetailStatus.objects.printing', { count: printing }),
      cancelled > 0
        ? t('printerDetailStatus.objects.cancelledCount', { count: cancelled })
        : undefined,
    ]
      .filter((part) => part !== undefined)
      .join(' · '),
  );

  const cancelling = $derived(
    projectCommand(CANCEL_OBJECT, {
      capabilities: device.capabilities,
      transitions: commands.transitions ?? [],
      state: wireState,
      locked: commands.locked ?? false,
      permitted: device.verbs,
    }),
  );
  // A printer that cannot skip an object is shown the list and no buttons.
  const actionable = $derived(cancelling.kind !== 'absent');
  const refusal = $derived(
    cancelling.kind === 'disabled' ? refusalText(cancelling.reason) : undefined,
  );

  let highlighted = $state<number | undefined>(undefined);
  let list = $state<HTMLElement | null>(null);

  // The object whose action was sent, and the list of objects it was sent
  // against. Its button stays busy until the printer reports the objects
  // again, so it never flips back to its old word while the answer is on its
  // way.
  let sent = $state.raw<{ id: number; against: unknown } | undefined>(
    undefined,
  );

  const pending = (row: PrintObjectRow): boolean =>
    sent?.id === row.id && sent.against === live;

  // The object a person asked to cancel, waiting for them to confirm. A
  // cancel cannot be taken back, so it is always asked.
  let asked = $state<PrintObjectRow | undefined>(undefined);

  const cancel = async (row: PrintObjectRow): Promise<void> => {
    if (cancelling.kind !== 'available' || row.cancelled) return;

    sent = { id: row.id, against: live };
    try {
      const outcome = await commands.onCommand(CANCEL_OBJECT, {
        id: String(row.id),
      });
      if (outcome !== undefined && outcome.kind !== 'accepted') {
        sent = undefined;
      }
    } catch {
      // The port reports a failed send itself. The button is freed so the
      // person can try again.
      sent = undefined;
    }
  };

  // A press on an object on the map asks to cancel it, as its row's button
  // does. An object that cannot be cancelled now, because it already is or
  // the printer takes no cancel, takes focus to its row instead, which says
  // why.
  const pick = (id: number): void => {
    highlighted = id;

    const object = rows.find((row) => row.id === id);
    if (
      object !== undefined &&
      !object.cancelled &&
      !pending(object) &&
      cancelling.kind === 'available' &&
      commands.sending !== true
    ) {
      asked = object;

      return;
    }

    const row = list?.querySelector<HTMLElement>(
      `[data-object-row="${String(id)}"]`,
    );
    row?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    row?.querySelector<HTMLElement>('button')?.focus({ preventScroll: true });
  };

  $effect(() => {
    if (path === undefined || layout === undefined || live.length === 0) return;
    void layout.read(path);
  });
</script>

<Card density="panel" data-slot="print-objects">
  <CardContent
    class="flex flex-col gap-4 pt-section-block pb-panel-padding-mobile @lg/card:pb-panel-padding"
  >
    <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
      <h2 class="text-xs font-medium text-muted-foreground">
        {t('printerDetailStatus.objects.heading')}
      </h2>
      <span
        class="font-mono text-sm text-muted-foreground tabular-nums"
        aria-live="polite"
      >
        {summary}
      </span>
    </div>

    <div class="@container/objects">
      <div class="grid gap-4 @2xl/objects:grid-cols-2 @2xl/objects:gap-6">
        <div class="flex min-w-0 flex-col gap-2">
          {#if mapped && area !== undefined}
            <BedMap
              {rows}
              {area}
              {highlighted}
              onhighlight={(id: number | undefined) => {
                highlighted = id;
              }}
              onpick={pick}
            />
          {:else if reading}
            <Skeleton
              class="aspect-square max-h-96 w-full"
              aria-label={t('printerDetailStatus.objects.mapLoading')}
            />
          {:else}
            <p
              class="flex aspect-square max-h-96 w-full items-center justify-center rounded-sm border border-dashed border-border p-6 text-center text-sm text-muted-foreground"
            >
              {fault === undefined
                ? t('printerDetailStatus.objects.noMap')
                : t('printerDetailStatus.objects.mapFailed', {
                    reason: fault.title,
                  })}
            </p>
          {/if}
        </div>

        <div class="relative min-h-0 min-w-0">
          <div
            bind:this={list}
            class="max-h-96 overflow-y-auto overscroll-contain @2xl/objects:absolute @2xl/objects:inset-0 @2xl/objects:max-h-none"
          >
            <ObjectList
              {rows}
              {highlighted}
              onhighlight={(id: number | undefined) => {
                highlighted = id;
              }}
              oncancel={(row: PrintObjectRow) => {
                asked = row;
              }}
              {pending}
              disabled={!actionable ||
                refusal !== undefined ||
                commands.sending === true}
              actions={actionable}
            />
          </div>
        </div>
      </div>
    </div>

    {#if refusal !== undefined}
      <p class="text-xs text-muted-foreground">{refusal}</p>
    {/if}
  </CardContent>
</Card>

<ConfirmDialog
  open={asked !== undefined}
  onOpenChange={(open) => {
    if (!open) asked = undefined;
  }}
  title={t('printerDetailStatus.objects.confirm.title', {
    name: asked === undefined ? '' : nameOf(asked),
  })}
  description={t('printerDetailStatus.objects.confirm.detail')}
  confirmLabel={t('printerDetailStatus.objects.confirm.action')}
  dismissLabel={t('printerDetailStatus.objects.confirm.keep')}
  onConfirm={() => {
    const row = asked;
    asked = undefined;
    if (row !== undefined) void cancel(row);
  }}
/>
