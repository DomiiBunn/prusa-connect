package printfile

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A printer hands on the two headers as the file wrote them. They are read
// with the bounds this package uses on a file it reads itself, and the bed
// keeps its origin, because an XL's bed shape starts below zero and the
// outlines are in the same coordinates.
func TestLayoutOfReadsTheHeadersAPrinterSends(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		objectsInfo string
		bedShape    string
		want        Layout
	}{
		{
			name: "two objects on an XL",
			objectsInfo: `{"objects":[{"name":"Cube","polygon":[[10,10],[20,10],[20,20]]},` +
				`{"name":"Cube (Instance 2)","polygon":[[30,10],[40,10],[41],[40,20]]}]}`,
			bedShape: "0x-9,360x-9,360x351,0x351",
			want: Layout{
				Objects: []LabelledObject{
					{ID: 0, Name: "Cube", Polygon: []Point{{10, 10}, {20, 10}, {20, 20}}},
					{ID: 1, Name: "Cube (Instance 2)", Polygon: []Point{{30, 10}, {40, 10}, {40, 20}}},
				},
				Bed: &Bounds{MinXMM: 0, MinYMM: -9, MaxXMM: 360, MaxYMM: 351},
			},
		},
		{
			name: "nothing said",
		},
		{
			name:        "objects that do not parse",
			objectsInfo: `{"objects":`,
			bedShape:    "nowhere",
		},
		{
			name:        "objects past the bound",
			objectsInfo: `{"objects":[{"name":"` + strings.Repeat("x", maxObjectsInfoBytes) + `"}]}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := LayoutOf(tc.objectsInfo, tc.bedShape)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("LayoutOf = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// A detailed outline is kept in at most maxOutlinePoints points that still
// follow its shape, and the layout written back as headers reads back the
// same.
func TestADetailedOutlineIsMadeSmallerAndReadsBackTheSame(t *testing.T) {
	t.Parallel()

	var polygon []string

	const points = 720
	for at := range points {
		angle := 2 * math.Pi * float64(at) / points
		// A circle of radius 20 with a ripple, as a scanned part has.
		radius := 20 + 0.05*math.Sin(angle*40)
		polygon = append(polygon, "["+strconv.FormatFloat(100+radius*math.Cos(angle), 'f', 3, 64)+
			","+strconv.FormatFloat(100+radius*math.Sin(angle), 'f', 3, 64)+"]")
	}

	layout := LayoutOf(`{"objects":[{"name":"Round","polygon":[`+strings.Join(polygon, ",")+`]}]}`,
		"0x-9,360x-9,360x351,0x351")

	require.Len(t, layout.Objects, 1)
	outline := layout.Objects[0].Polygon
	require.LessOrEqual(t, len(outline), maxOutlinePoints)
	require.GreaterOrEqual(t, len(outline), 16, "the circle lost its shape")

	for _, point := range outline {
		require.InDelta(t, 20, math.Hypot(point.X-100, point.Y-100), 0.2, "a kept point is off the circle")
	}

	objectsInfo, bedShape := layout.Headers()
	require.Equal(t, layout, LayoutOf(objectsInfo, bedShape))
}
