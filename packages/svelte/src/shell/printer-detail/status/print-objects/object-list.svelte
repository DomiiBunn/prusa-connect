<!--
  The objects of the print, one row each: the number the map and the
  printer's screen show, the slicer's name, and Cancel. A cancelled object
  stays cancelled for the rest of the print, so its row says so and offers
  nothing. The row is what a keyboard and a screen reader use. The map beside
  it is a picture of it.
-->
<script lang="ts">
  import { t } from '../../../../i18n';
  import { Badge, Button } from '../../../../primitives';
  import { nameOf } from './objects';
  import type { PrintObjectRow } from './types';

  let {
    rows,
    highlighted,
    onhighlight,
    oncancel,
    pending,
    actions = true,
    disabled = false,
  }: {
    rows: readonly PrintObjectRow[];
    highlighted: number | undefined;
    onhighlight: (id: number | undefined) => void;
    /** Asks to stop printing one object. */
    oncancel: (row: PrintObjectRow) => void;
    /** Whether the row's cancel is under way. */
    pending: (row: PrintObjectRow) => boolean;
    /** Whether the printer can skip an object at all. Without it no row has a button. */
    actions?: boolean;
    /** The printer takes no cancel now. */
    disabled?: boolean;
  } = $props();
</script>

<ol class="flex flex-col gap-px" data-slot="object-list">
  {#each rows as row (row.id)}
    {@const lit = row.id === highlighted}
    {@const name = nameOf(row)}
    <li
      data-object-row={row.id}
      data-cancelled={row.cancelled}
      data-highlighted={lit}
      class={[
        'flex min-h-control-height items-center gap-3 rounded-sm ps-1 pe-1 transition-colors motion-reduce:transition-none',
        lit && 'bg-accent',
      ]}
      onpointerenter={() => {
        onhighlight(row.id);
      }}
      onpointerleave={() => {
        onhighlight(undefined);
      }}
      onfocusin={() => {
        onhighlight(row.id);
      }}
      onfocusout={() => {
        onhighlight(undefined);
      }}
    >
      <Badge
        variant={row.cancelled ? 'outline' : 'secondary'}
        mono
        numeric
        class="min-w-7 justify-center"
      >
        {row.number}
      </Badge>
      <span
        class={[
          'min-w-0 flex-1 truncate text-sm',
          row.cancelled && 'text-muted-foreground line-through',
        ]}
        title={name}
      >
        {name}
      </span>
      {#if row.cancelled}
        <span class="shrink-0 pe-2 text-xs text-muted-foreground">
          {t('printerDetailStatus.objects.cancelled')}
        </span>
      {:else if actions}
        <Button
          size="sm"
          variant="secondary"
          class="shrink-0"
          {disabled}
          pending={pending(row)}
          aria-label={t('printerDetailStatus.objects.cancelNamed', { name })}
          onclick={() => {
            oncancel(row);
          }}
        >
          {t('printerDetailStatus.objects.cancel')}
        </Button>
      {/if}
    </li>
  {/each}
</ol>
