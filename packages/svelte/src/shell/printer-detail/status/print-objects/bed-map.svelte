<!--
  The bed seen from above, front edge at the bottom, with each object's
  outline where the slicer placed it and its number on it.

  The list beside it carries every name, state and action, so the map is a
  picture of the list for a pointer and is hidden from assistive technology.
  Pressing an object on the map does what its row's button does.

  The viewBox is in the bed's millimetres with the depth turned over, so the
  outlines are drawn as the file wrote them and the browser does the scaling.
  Strokes do not scale, so a line is one pixel on any bed.
-->
<script lang="ts">
  import { badgeRadiusOf, centreOf, gridOf, pointsOf } from './objects';
  import type { BedArea, PrintObjectRow } from './types';
  import { BADGE, NUMBER, SHAPE, toneOf } from './variants';

  let {
    rows,
    area,
    highlighted,
    onhighlight,
    onpick,
  }: {
    rows: readonly PrintObjectRow[];
    area: BedArea;
    /** The object a pointer or the keyboard is on, in the list or here. */
    highlighted: number | undefined;
    onhighlight: (id: number | undefined) => void;
    /** An object was pressed on the map. The card asks to cancel it. */
    onpick: (id: number) => void;
  } = $props();

  const id = $props.id();
  const hatch = `bed-map-hatch-${id}`;

  /** A grid line every fifty millimetres, as the printed sheet has them. */
  const GRID_STEP_MM = 50;

  const width = $derived(area.maxX - area.minX);
  const depth = $derived(area.maxY - area.minY);
  const viewBox = $derived(
    [area.minX, -area.maxY, width, depth].map(String).join(' '),
  );
  const grid = $derived(gridOf(area, GRID_STEP_MM));
  const corner = $derived(Math.max(width, depth) / 80);
  const hatchStep = $derived(Math.max(width, depth) / 90);

  const drawn = $derived(
    rows
      .filter((row) => row.outline !== undefined)
      .map((row) => {
        const outline = row.outline ?? [];
        const centre = centreOf(outline);

        return {
          row,
          points: pointsOf(outline),
          x: centre.x,
          y: -centre.y,
          radius: badgeRadiusOf(outline, area),
        };
      })
      // The object under the pointer is drawn last, so its outline is never
      // hidden under a neighbour's.
      .sort(
        (a, b) =>
          Number(a.row.id === highlighted) - Number(b.row.id === highlighted),
      ),
  );
</script>

<svg
  {viewBox}
  class="block h-auto max-h-96 w-full touch-manipulation select-none"
  aria-hidden="true"
  data-slot="bed-map"
>
  <defs>
    <pattern
      id={hatch}
      patternUnits="userSpaceOnUse"
      width={hatchStep}
      height={hatchStep}
      patternTransform="rotate(45)"
    >
      <line
        x1="0"
        y1="0"
        x2="0"
        y2={hatchStep}
        class="stroke-muted-foreground/45"
        stroke-width={hatchStep / 3}
      />
    </pattern>
  </defs>

  <rect
    x={area.minX}
    y={-area.maxY}
    {width}
    height={depth}
    rx={corner}
    class="fill-muted stroke-border"
    vector-effect="non-scaling-stroke"
  />
  <g class="stroke-border" stroke-width="1">
    {#each grid.xs as x (x)}
      <line
        x1={x}
        x2={x}
        y1={-area.maxY}
        y2={-area.minY}
        vector-effect="non-scaling-stroke"
      />
    {/each}
    {#each grid.ys as y (y)}
      <line
        x1={area.minX}
        x2={area.maxX}
        y1={-y}
        y2={-y}
        vector-effect="non-scaling-stroke"
      />
    {/each}
  </g>

  {#each drawn as object (object.row.id)}
    {@const lit = object.row.id === highlighted}
    {@const tone = toneOf(object.row.cancelled, lit)}
    <!-- The row in the list is the control a keyboard uses. This is its
         picture, and a press on it does what the row's button does. -->
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <g
      data-object={object.row.id}
      data-cancelled={object.row.cancelled}
      data-highlighted={lit}
      class="group/object cursor-pointer"
      onpointerenter={() => {
        onhighlight(object.row.id);
      }}
      onpointerleave={() => {
        onhighlight(undefined);
      }}
      onclick={() => {
        onpick(object.row.id);
      }}
    >
      <polygon
        points={object.points}
        vector-effect="non-scaling-stroke"
        stroke-width={lit ? 2.5 : 1.5}
        stroke-dasharray={object.row.cancelled ? '4 3' : undefined}
        data-tone={tone}
        class={['transition-colors motion-reduce:transition-none', SHAPE[tone]]}
      />
      {#if object.row.cancelled}
        <polygon
          points={object.points}
          fill="url(#{hatch})"
          class="pointer-events-none"
        />
      {/if}
      <circle
        cx={object.x}
        cy={object.y}
        r={object.radius}
        vector-effect="non-scaling-stroke"
        class={['transition-colors motion-reduce:transition-none', BADGE[tone]]}
      />
      <text
        x={object.x}
        y={object.y}
        font-size={object.radius * (object.row.number >= 100 ? 0.8 : 1.05)}
        text-anchor="middle"
        dominant-baseline="central"
        class={['font-mono font-medium tabular-nums', NUMBER[tone]]}
      >
        {object.row.number}
      </text>
    </g>
  {/each}
</svg>
