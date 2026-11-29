package app

// Where the objects of a file on a printer lie on the bed.
//
// A printer reads a file's headers when it is asked about that one file, the
// question the thumbnail asks, and xbuddy firmware sends every header it does
// not know beside the picture. objects_info and bed_shape are two of them. So
// readThumbnail keeps them here as well, and a page that draws the objects of
// the print that is running costs the printer nothing more than its picture
// already did.

import (
	"context"
	"sync"

	"github.com/prusa3d/prusa-connect/internal/authz"
	"github.com/prusa3d/prusa-connect/internal/printfile"
	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
)

// fileObjectEntries is how many files' layouts are held at once. A layout is
// held only for a file somebody asked about, and the page that asks draws the
// print that is running, so this is a few per printer.
const fileObjectEntries = 256

// layoutCache holds the layout of each version of a printer file that was
// asked about. It is keyed like the pictures, so a file replaced under the
// same name is a different key. It is kept in memory only: the pictures are
// kept on disk because a printer is asked for every file of a folder, and a
// layout is asked for one file at a time.
type layoutCache struct {
	mu      sync.Mutex
	entries map[previewKey]printfile.Layout
	order   []previewKey
}

func newLayoutCache() *layoutCache {
	return &layoutCache{entries: make(map[previewKey]printfile.Layout)}
}

// get returns the layout held for this version of this file. A nil cache
// holds nothing.
func (c *layoutCache) get(key previewKey) (printfile.Layout, bool) {
	if c == nil {
		return printfile.Layout{}, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	found, ok := c.entries[key]

	return found, ok
}

// put records one layout and drops the oldest past fileObjectEntries.
func (c *layoutCache) put(key previewKey, layout printfile.Layout) {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, seen := c.entries[key]; !seen {
		c.order = append(c.order, key)
	}

	c.entries[key] = layout

	for len(c.order) > fileObjectEntries {
		delete(c.entries, c.order[0])
		c.order = c.order[1:]
	}
}

// FileObjects returns where the objects of one print file on a printer's own
// storage lie on the bed.
//
// It takes operate for the reason Thumbnail does, and it finds the version of
// the file the same way: from size and modified when the caller names them,
// else from the held listing of the file's folder. A layout held for that
// version answers without asking the printer.
func (d *devices) FileObjects(
	ctx context.Context, principal string, id string, path string, size int64, modified int64,
) (httpapi.DeviceFileObjects, error) {
	entry, err := d.reachLive(ctx, principal, id, authz.ActionOperate)
	if err != nil {
		return httpapi.DeviceFileObjects{}, err
	}

	listed := d.listedVersion(id, path)
	if size <= 0 && listed.size > 0 {
		path, size, modified = listed.path, listed.size, listed.modified
	}

	if size > 0 {
		if held, ok := d.layouts.get(previewKey{device: id, path: path, size: size, modified: modified}); ok {
			return fileObjectsOf(held), nil
		}
	}

	file, _, err := d.readThumbnail(ctx, entry, path, listed)
	if err != nil {
		return httpapi.DeviceFileObjects{}, err
	}

	if file.Folder {
		return httpapi.DeviceFileObjects{Objects: []httpapi.PrintObject{}}, nil
	}

	return fileObjectsOf(printfile.LayoutOf(file.ObjectsInfo, file.BedShape)), nil
}

// fileObjectsOf is one layout as the API writes it. Objects is never nil, so
// a file that labels none answers an empty list and not a missing one.
func fileObjectsOf(layout printfile.Layout) httpapi.DeviceFileObjects {
	out := httpapi.DeviceFileObjects{Objects: printObjectsOf(layout.Objects)}
	if out.Objects == nil {
		out.Objects = []httpapi.PrintObject{}
	}

	if layout.Bed != nil {
		out.Bed = &httpapi.PrintBounds{
			MinXMM: layout.Bed.MinXMM, MinYMM: layout.Bed.MinYMM,
			MaxXMM: layout.Bed.MaxXMM, MaxYMM: layout.Bed.MaxYMM,
		}
	}

	return out
}
