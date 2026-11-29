package printfile

import (
	"reflect"
	"strings"
	"testing"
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
