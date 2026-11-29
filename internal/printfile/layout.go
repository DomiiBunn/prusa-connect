package printfile

import (
	"encoding/json"
	"strconv"
	"strings"
)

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

// Headers writes the layout back as the two headers it was read from, with
// the outlines as they were made smaller, so LayoutOf reads the same layout
// out of them. A layout of no objects and no bed is two empty texts.
func (l Layout) Headers() (objectsInfo string, bedShape string) {
	if len(l.Objects) > 0 {
		type object struct {
			Name    string       `json:"name"`
			Polygon [][2]float64 `json:"polygon"`
		}

		doc := struct {
			Objects []object `json:"objects"`
		}{Objects: make([]object, 0, len(l.Objects))}

		for _, labelled := range l.Objects {
			polygon := make([][2]float64, 0, len(labelled.Polygon))
			for _, point := range labelled.Polygon {
				polygon = append(polygon, [2]float64{point.X, point.Y})
			}

			doc.Objects = append(doc.Objects, object{Name: labelled.Name, Polygon: polygon})
		}

		if encoded, err := json.Marshal(doc); err == nil {
			objectsInfo = string(encoded)
		}
	}

	if l.Bed != nil {
		corner := func(x, y float64) string {
			return strconv.FormatFloat(x, 'f', -1, 64) + "x" + strconv.FormatFloat(y, 'f', -1, 64)
		}

		bedShape = strings.Join([]string{
			corner(l.Bed.MinXMM, l.Bed.MinYMM), corner(l.Bed.MaxXMM, l.Bed.MinYMM),
			corner(l.Bed.MaxXMM, l.Bed.MaxYMM), corner(l.Bed.MinXMM, l.Bed.MaxYMM),
		}, ",")
	}

	return objectsInfo, bedShape
}
