// Where the objects of the print on a printer's bed lie.
//
// The printer reads them out of the file it is printing, so one read answers
// for one file. The print changes while the page is open, so the store reads
// again when it is asked about another file and drops the answer about the
// one before.
import type { PrusaConnect } from '@prusa/connect';

import { type DataFault, faultOf } from './fault';
import { type DeviceFileObjects, readFileObjects } from './services/device';

/** What this store needs of the SDK, and no more. */
export type PrintLayoutClient = Pick<PrusaConnect, 'getDeviceFileObjects'>;

/**
 * Per printer page, so a class (svelte-5.md). The client comes in through the
 * constructor, which lets a test hand it a fake.
 */
export class PrintLayout {
  readonly #client: PrintLayoutClient;
  readonly #deviceId: string;

  #path = $state<string | undefined>(undefined);
  #layout = $state.raw<DeviceFileObjects | undefined>(undefined);
  #loading = $state(false);
  #error = $state<DataFault | undefined>(undefined);
  #flight: AbortController | undefined;
  #pending: Promise<void> | undefined;

  constructor(client: PrintLayoutClient, deviceId: string) {
    this.#client = client;
    this.#deviceId = deviceId;
  }

  /** The file the answer is about, or undefined before the first read. */
  get path(): string | undefined {
    return this.#path;
  }

  /**
   * Where the file's objects lie. Undefined until the read has answered, and
   * an empty list of objects for a file that labels none.
   */
  get layout(): DeviceFileObjects | undefined {
    return this.#layout;
  }

  /** True while a read of the current file is in flight. */
  get loading(): boolean {
    return this.#loading;
  }

  /** The refusal, as a code and never as a sentence. */
  get error(): DataFault | undefined {
    return this.#error;
  }

  /**
   * Reads where the objects of the file at `path` lie. A file already read,
   * or being read, is not asked about again (svelte-data.md). Another file
   * aborts the read before it, so a late answer about the print that ended
   * never lands on the one that started.
   */
  read(path: string): Promise<void> {
    if (path === this.#path) {
      if (this.#pending) return this.#pending;
      if (this.#layout !== undefined) return Promise.resolve();
    }

    this.#flight?.abort();
    const flight = new AbortController();
    this.#flight = flight;
    if (path !== this.#path) {
      this.#path = path;
      this.#layout = undefined;
    }
    this.#error = undefined;
    this.#loading = true;

    const pending = this.#read(path, flight).finally(() => {
      if (this.#pending === pending) this.#pending = undefined;
    });
    this.#pending = pending;

    return pending;
  }

  async #read(path: string, flight: AbortController): Promise<void> {
    try {
      const layout = await readFileObjects(
        this.#client,
        this.#deviceId,
        path,
        flight.signal,
      );
      if (flight !== this.#flight) return;
      this.#layout = layout;
    } catch (thrown) {
      if (flight !== this.#flight) return;
      this.#error = faultOf(thrown);
    } finally {
      if (flight === this.#flight) this.#loading = false;
    }
  }
}
