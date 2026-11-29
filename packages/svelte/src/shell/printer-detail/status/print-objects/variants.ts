// How an object is drawn on the map, by what the printer does with it and
// whether a pointer or the keyboard is on it.

/** The four looks an object takes. */
export type ObjectTone =
  'printing' | 'printingLit' | 'cancelled' | 'cancelledLit';

/** The tone of one object. */
export const toneOf = (cancelled: boolean, lit: boolean): ObjectTone => {
  if (cancelled) return lit ? 'cancelledLit' : 'cancelled';

  return lit ? 'printingLit' : 'printing';
};

/** The outline's fill and stroke. */
export const SHAPE: Record<ObjectTone, string> = {
  printing: 'fill-primary/20 stroke-primary',
  printingLit: 'fill-primary/55 stroke-primary',
  cancelled: 'fill-muted-foreground/10 stroke-muted-foreground',
  cancelledLit: 'fill-muted-foreground/30 stroke-foreground',
};

/** The disc the number sits on. */
export const BADGE: Record<ObjectTone, string> = {
  printing: 'fill-card stroke-primary',
  printingLit: 'fill-foreground stroke-primary',
  cancelled: 'fill-card stroke-muted-foreground',
  cancelledLit: 'fill-foreground stroke-muted-foreground',
};

/** The number itself. */
export const NUMBER: Record<ObjectTone, string> = {
  printing: 'fill-foreground',
  printingLit: 'fill-background',
  cancelled: 'fill-muted-foreground',
  cancelledLit: 'fill-background',
};
