package app

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prusa3d/prusa-connect/internal/kernel/lane"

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

// A print this process sees running has its file's layout read at once, so a
// page that opens on the print finds it held. It is read once per print, and
// again after a restart, which forgets what memory held.
func TestTheLayoutOfARunningPrintIsReadBeforeAnyoneAsks(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-WARM")
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	report := func(paths map[string]string) {
		for _, path := range sortedPaths(paths) {
			walk.patches <- connectorapi.StatePatch{Path: path, Value: json.RawMessage(paths[path])}
		}

		require.Eventually(t, func() bool {
			plane.mu.Lock()
			defer plane.mu.Unlock()

			return plane.entries[id] != nil
		}, time.Second, time.Millisecond)
		time.Sleep(20 * time.Millisecond)
		plane.flush()
	}

	report(map[string]string{
		"/state":    `"PRINTING"`,
		"/job/id":   `"7"`,
		"/job/path": `"usb/a.bgcode"`,
	})
	require.Eventually(t, func() bool { return walk.askedAbout()["usb/a.bgcode"] == 1 },
		5*time.Second, 5*time.Millisecond, "the running print's file was not asked about")

	report(map[string]string{"/job/progress": `40`})
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"], "the print's file was asked about twice")

	got, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err)
	require.Len(t, got.Objects, 1)
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"], "the page asked the printer again")

	// The restart: nothing announced, nothing in memory.
	clear(plane.announcedJobs)
	plane.layouts = newLayoutCache()

	report(map[string]string{"/job/progress": `41`})
	require.Eventually(t, func() bool { return walk.askedAbout()["usb/a.bgcode"] == 2 },
		5*time.Second, 5*time.Millisecond, "a print found running after a restart was not read")
}

// Two callers asking about one file at once cost the printer one question.
func TestTwoAsksForOneFileShareOneQuestion(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-SHARED")
	walk.block = make(chan struct{})
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	var group sync.WaitGroup

	answers := make([]httpapi.DeviceFileObjects, 2)
	for at := range answers {
		group.Go(func() {
			found, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
			assert.NoError(t, err)
			answers[at] = found
		})
	}

	require.Eventually(t, func() bool { return walk.waiting() == 1 }, time.Second, time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	close(walk.block)
	group.Wait()

	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"])
	require.Len(t, answers[0].Objects, 1)
	require.Equal(t, answers[0], answers[1])
}

// A caller that stops waiting does not take the answer from another one
// waiting on the same question.
func TestACallerThatLeavesDoesNotCancelTheSharedQuestion(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-LEAVES")
	walk.block = make(chan struct{})
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	leaving, leave := context.WithCancel(t.Context())

	left := make(chan error, 1)
	go func() {
		_, err := plane.FileObjects(leaving, owner, id, "usb/a.bgcode", 10, 1)
		left <- err
	}()

	require.Eventually(t, func() bool { return walk.waiting() == 1 }, time.Second, time.Millisecond)

	stayed := make(chan httpapi.DeviceFileObjects, 1)
	go func() {
		found, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
		assert.NoError(t, err)
		stayed <- found
	}()

	require.Eventually(t, func() bool {
		plane.readsMu.Lock()
		defer plane.readsMu.Unlock()

		for _, read := range plane.reads {
			if read.waiting == 2 {
				return true
			}
		}

		return false
	}, time.Second, time.Millisecond, "the second caller never joined the question")

	leave()
	require.ErrorIs(t, <-left, context.Canceled)

	close(walk.block)
	require.Len(t, (<-stayed).Objects, 1)
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"])
}

// What the printer said is kept on disk, so a restart answers from there and
// asks the printer nothing. It is parsed again on the way back.
func TestTheLayoutOfAFileOutlivesARestart(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	walk := newWalkSession("SIM-OBJECTS-DISK")
	plane, id, owner := arriveObjects(t, objectsSession{walk})
	disk, err := openThumbnailDisk(dir, 1<<20)
	require.NoError(t, err)
	plane.layoutDisk = disk

	want, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err)
	require.Len(t, want.Objects, 1)

	// The restart: the printer keeps its id, memory holds nothing, and the
	// directory is opened again.
	plane.layouts = newLayoutCache()
	reopened, err := openThumbnailDisk(dir, 1<<20)
	require.NoError(t, err)
	plane.layoutDisk = reopened

	got, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"], "the restarted server asked the printer again")
}

// A question nobody waits on any more is not left running.
func TestAQuestionNobodyWaitsOnStops(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-ABANDONED")
	walk.block = make(chan struct{})
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	leaving, leave := context.WithCancel(t.Context())

	left := make(chan error, 1)
	go func() {
		_, err := plane.FileObjects(leaving, owner, id, "usb/a.bgcode", 10, 1)
		left <- err
	}()

	require.Eventually(t, func() bool { return walk.waiting() == 1 }, time.Second, time.Millisecond)
	leave()
	require.ErrorIs(t, <-left, context.Canceled)

	require.Eventually(t, func() bool { return walk.waiting() == 0 }, time.Second, time.Millisecond,
		"the printer was still asked about the file after everybody left")
}

// A caller who asks just after everybody left a question gets a question of
// its own, and an answer, not the one that was given up.
func TestACallerAfterEverybodyLeftGetsAnAnswer(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-AGAIN")
	walk.block = make(chan struct{})
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	leaving, leave := context.WithCancel(t.Context())

	left := make(chan error, 1)
	go func() {
		_, err := plane.FileObjects(leaving, owner, id, "usb/a.bgcode", 10, 1)
		left <- err
	}()

	require.Eventually(t, func() bool { return walk.waiting() == 1 }, time.Second, time.Millisecond)
	leave()
	require.ErrorIs(t, <-left, context.Canceled)

	close(walk.block)

	got, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
	require.NoError(t, err, "the second caller joined the question that was given up")
	require.Len(t, got.Objects, 1)
}

// A person who joins a question the warm-up asked in the background lane
// promotes it, so the page does not wait behind background work.
func TestAPersonJoiningABackgroundQuestionPromotesIt(t *testing.T) {
	t.Parallel()

	walk := newWalkSession("SIM-OBJECTS-PROMOTE")
	walk.block = make(chan struct{})
	plane, id, owner := arriveObjects(t, objectsSession{walk})

	plane.mu.Lock()
	entry := plane.entries[id]
	plane.mu.Unlock()

	background := lane.NewBackground()
	warmed := make(chan struct{})
	go func() {
		defer close(warmed)
		_, _, _ = plane.readThumbnail(lane.WithBackground(t.Context(), background), entry, "usb/a.bgcode", previewKey{})
	}()

	require.Eventually(t, func() bool { return walk.waiting() == 1 }, time.Second, time.Millisecond)

	asked := make(chan error, 1)
	go func() {
		_, err := plane.FileObjects(t.Context(), owner, id, "usb/a.bgcode", 10, 1)
		asked <- err
	}()

	select {
	case <-background.Promoted():
	case <-time.After(time.Second):
		t.Fatal("the person's request left the question in the background lane")
	}

	close(walk.block)
	require.NoError(t, <-asked)
	<-warmed
	require.Equal(t, 1, walk.askedAbout()["usb/a.bgcode"])
}
