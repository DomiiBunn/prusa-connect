import type { DataFault, DeviceFileObjects } from '../../../../data';
import type { Device } from '../../../../domain';
import type { CommandPort } from '../../types';

/** One point of an outline, in millimetres in the bed's coordinates. */
export interface ObjectPoint {
  readonly x: number;
  readonly y: number;
}

/** The rectangle the map draws, in millimetres in the bed's coordinates. */
export interface BedArea {
  readonly minX: number;
  readonly minY: number;
  readonly maxX: number;
  readonly maxY: number;
}

/** One object of the print, as the card draws it. */
export interface PrintObjectRow {
  /** The printer's own number for it, which the commands take. */
  readonly id: number;
  /** The number a person reads, counted from one as the printer's screen does. */
  readonly number: number;
  /** The label the slicer gave it, or undefined when nobody said. */
  readonly name: string | undefined;
  readonly cancelled: boolean;
  /** Where it lies on the bed, or undefined when the file does not say. */
  readonly outline: readonly ObjectPoint[] | undefined;
}

/** What the card reads of where the file's objects lie. */
export interface PrintLayoutSource {
  readonly path: string | undefined;
  readonly layout: DeviceFileObjects | undefined;
  readonly loading: boolean;
  readonly error: DataFault | undefined;
  read(path: string): Promise<void>;
}

export interface PrintObjectsProps {
  /** The printer's record. The objects and their cancelled flags are read off its print. */
  device: Device;
  commands: CommandPort;
  /** The machine's own word for what it is doing, as the wire spells it. */
  wireState: string;
  /** The file the print runs, as the printer names it. */
  path: string | undefined;
  /** Where the file's objects lie. Without it the card draws the list alone. */
  layout?: PrintLayoutSource | undefined;
}
