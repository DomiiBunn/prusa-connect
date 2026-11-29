<!--
  Omitted Absent: a printer that cannot skip an object reports no objects,
  and the Status panel then draws no card.
-->
<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';

  import type { DataFault } from '../../../../data';
  import { PLATE, printingPlate } from '../../../../test/print-objects';
  import type { CommandPort } from '../../types';
  import PrintObjects from './print-objects.svelte';
  import type { PrintLayoutSource } from './types';

  const { Story } = defineMeta({
    title: 'Parts/Screen components/Printer Detail/Print objects',
    component: PrintObjects,
  });

  const PATH = '/usb/CLIPS_~1.GCO';

  const commands: CommandPort = {
    onCommand: () => Promise.resolve({ kind: 'accepted' }),
  };

  const answered = (
    layout: PrintLayoutSource['layout'],
    error?: DataFault,
  ): PrintLayoutSource => ({
    path: PATH,
    layout,
    loading: false,
    error,
    read: () => Promise.resolve(),
  });

  const reading: PrintLayoutSource = {
    path: PATH,
    layout: undefined,
    loading: true,
    error: undefined,
    // A read that never lands.
    read: () => new Promise<void>(() => undefined),
  };

  const timeout: DataFault = {
    code: 'core.printer/TIMEOUT',
    status: 504,
    params: {},
    message: 'the printer did not answer in time',
    traceId: undefined,
  };
  const failed = answered(undefined, timeout);
</script>

<Story name="Printing" asChild>
  <PrintObjects
    device={printingPlate([3, 12])}
    {commands}
    wireState="PRINTING"
    path={PATH}
    layout={answered(PLATE)}
  />
</Story>

<Story name="Reading the file" asChild>
  <PrintObjects
    device={printingPlate()}
    {commands}
    wireState="PRINTING"
    path={PATH}
    layout={reading}
  />
</Story>

<Story name="No positions in the file" asChild>
  <PrintObjects
    device={printingPlate([1])}
    {commands}
    wireState="PRINTING"
    path={PATH}
    layout={answered({ objects: [] })}
  />
</Story>

<Story name="Failed" asChild>
  <PrintObjects
    device={printingPlate()}
    {commands}
    wireState="PRINTING"
    path={PATH}
    layout={failed}
  />
</Story>

<Story name="Not permitted" asChild>
  <PrintObjects
    device={printingPlate([0], { verbs: [] })}
    {commands}
    wireState="PRINTING"
    path={PATH}
    layout={answered(PLATE)}
  />
</Story>
