package printfile

// Layout is where a print file's objects lie on the bed: the objects the
// slicer labelled, with their outlines, and the printable area they were
// placed on.
type Layout struct {
	// Objects are the labelled objects in the order of objects_info. Empty
	// when the file labels none.
	Objects []LabelledObject
	// Bed is the rectangle the file's bed shape spans, in the same
	// coordinates as the outlines, and nil when the file names no shape.
	Bed *Bounds
}

// LayoutOf reads a Layout from the two headers a printer reads out of a
// file it holds, objects_info and bed_shape. The values are bounded and
// parsed the way they are when this package reads the file itself, so a value
// too long or not well formed is no value.
func LayoutOf(objectsInfo, bedShape string) Layout {
	collected := newCollector()
	collected.put(keyObjectsInfo, objectsInfo)
	collected.put(keyBedShape, bedShape)

	return Layout{
		Objects: labelledObjects(collected.values[keyObjectsInfo]),
		Bed:     bedAreaOf(collected.values[keyBedShape]),
	}
}
