package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
	"github.com/prusa3d/prusa-connect/sdk/connectorapi"
)

// objectsSession is the walk's printer, whose a.bgcode labels one object on
// an XL bed. b.gcode labels none.
type objectsSession struct {
	*walkSession
}

func (s objectsSession) List(ctx context.Context, path string) (connectorapi.Listing, error) {
	listing, err := s.walkSession.List(ctx, path)
	if err == nil && path == "usb/a.bgcode" {
		listing.Directory.ObjectsInfo = `{"objects":[{"name":"Cube","polygon":[[10,10],[20,10],[20,20]]}]}`
		listing.Directory.BedShape = "0x-9,360x-9,360x351,0x351"
	}

	return listing, err //nolint:wrapcheck // the fake answers as the printer did.
}

// The objects of a file are read by the question the picture asks, and held
// for the version of the file the printer reported. A second request for that
// version, and a request after the thumbnail route asked, cost the printer
// nothing.
func TestTheObjectsOfAFileOnAPrinterAreAskedForOnce(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-1")
	session := objectsSession{walk}
	plane, id, owner := arriveObjects(t, session)

	want := httpapi.DeviceFileObjects{
		Objects: []httpapi.PrintObject{{ID: 0, Name: "Cube", Outline: []httpapi.PrintPoint{
			{X: 10, Y: 10}, {X: 20, Y: 10}, {X: 20, Y: 20},
		}}},
		Bed: &httpapi.PrintBounds{MinXMM: 0, MinYMM: -9, MaxXMM: 360, MaxYMM: 351},
	}

	got, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err)
	require.Equal(t, want, got)

	got, err = plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"], "the held objects were not used")

	_, err = plane.Thumbnail(t.Context(), owner, id, "usb/b.gcode", 0, 0)
	require.ErrorContains(t, err, "carries no picture")

	got, err = plane.FileObjects(t.Context(), owner, id, "usb/b.gcode", 20, 2)
	require.NoError(t, err)
	require.Equal(t, httpapi.DeviceFileObjects{Objects: []httpapi.PrintObject{}}, got,
		"a file that labels nothing must answer an empty list")
	require.Equal(t, 1, walk.askedAbout()["usb/b.gcode"], "what the thumbnail learned was not used")
}

// A folder labels nothing, and asking about one is not a fault.
func TestTheObjectsOfAFolderAreNone(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-2")
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	got, err := plane.FileObjects(t.Context(), owner, id, "usb/folder", 0, 0)
	require.NoError(t, err)
	require.Equal(t, httpapi.DeviceFileObjects{Objects: []httpapi.PrintObject{}}, got)
}

// arriveObjects admits the session as a printing printer, so no thumbnail walk
// asks the printer anything the test did not.
func arriveObjects(t *testing.T, session objectsSession) (*devices, string, string) {
	t.Helper()

	plane, id, owner := arriveWalkingAs(t, session, session.walkSession, "PRINTING")
	plane.layouts = newLayoutCache()

	return plane, id, owner
}
