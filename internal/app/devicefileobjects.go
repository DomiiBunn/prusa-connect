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
	"encoding/json"
	"log/slog"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/prusa3d/prusa-connect/internal/app/config"
	"github.com/prusa3d/prusa-connect/internal/authz"
	"github.com/prusa3d/prusa-connect/internal/kernel/lane"
	"github.com/prusa3d/prusa-connect/internal/printfile"
	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
	"github.com/prusa3d/prusa-connect/sdk/connectorapi"
)

// fileObjectEntries is how many files' layouts are held at once. A layout is
// held only for a file somebody asked about, and the page that asks draws the
// print that is running, so this is a few per printer.
const fileObjectEntries = 256

// layoutCache holds the layout of each version of a printer file that was
// asked about. It is keyed like the pictures, so a file replaced under the
// same name is a different key. The disk copy beside it, layoutDisk, is what
// outlives a restart.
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
		if held, ok := d.heldLayout(previewKey{device: id, path: path, size: size, modified: modified}); ok {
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

// layoutDiskDir is where the layouts are kept, beside the pictures.
const layoutDiskDir = "printer-objects"

// layoutDiskShare is the part of core.device_thumbnail_disk_bytes the
// layouts take. A layout is a few kilobytes of text and a picture tens of
// them, and a layout is kept only for a file somebody printed or asked about.
const layoutDiskShare = 16

// layoutDiskOf opens the disk copy of the layouts when
// core.device_thumbnail_disk keeps the pictures there. Off, or a directory
// that cannot be made, keeps them in memory only.
func layoutDiskOf(ctx context.Context, core config.Core, logger *slog.Logger) *thumbnailDisk {
	if !*core.DeviceThumbnailDisk {
		return nil
	}

	disk, err := openThumbnailDisk(
		filepath.Join(filepath.Dir(core.Overlay), layoutDiskDir),
		int64(core.DeviceThumbnailDiskBytes/layoutDiskShare))
	if err != nil {
		logger.WarnContext(ctx, "where the objects of printer files lie is kept in memory only", "error", err.Error())

		return nil
	}

	return disk
}

// layoutHeaders is what the disk keeps of one version of a file: the two
// headers, written back from the layout read out of what the printer sent.
// They are parsed again when they are read back, with the bounds a fresh
// answer passes, because a file on disk can be changed under the server.
type layoutHeaders struct {
	ObjectsInfo string `json:"objects_info,omitempty"`
	BedShape    string `json:"bed_shape,omitempty"`
}

// keepLayout holds where the objects of one version of a file lie, in memory
// and on disk.
func (d *devices) keepLayout(key previewKey, file connectorapi.File) {
	layout := printfile.LayoutOf(file.ObjectsInfo, file.BedShape)
	d.layouts.put(key, layout)

	// The disk keeps the layout as it was read, outlines made smaller, and
	// not the text the printer sent.
	objectsInfo, bedShape := layout.Headers()

	raw, err := json.Marshal(layoutHeaders{ObjectsInfo: objectsInfo, BedShape: bedShape})
	if err == nil {
		d.layoutDisk.putRaw(key, raw)
	}
}

// heldLayout returns what is kept for one version of a file, from memory or
// else from disk. A layout read from disk is held in memory too.
func (d *devices) heldLayout(key previewKey) (printfile.Layout, bool) {
	if held, ok := d.layouts.get(key); ok {
		return held, true
	}

	raw, ok := d.layoutDisk.getRaw(key)
	if !ok {
		return printfile.Layout{}, false
	}

	var headers layoutHeaders
	if json.Unmarshal(raw, &headers) != nil {
		return printfile.Layout{}, false
	}

	layout := printfile.LayoutOf(headers.ObjectsInfo, headers.BedShape)
	d.layouts.put(key, layout)

	return layout, true
}

// warmLayout asks a printer, in the background, about the file of a print it
// is running, so a page that opens on the print finds where the objects lie
// already held. It is called once per print this process sees, for a print
// that starts and for one that was running when this process came back. A
// version already held, a file that is no print file, and a plane that is
// closing ask nothing.
func (d *devices) warmLayout(id string, file string) {
	if d.layouts == nil || d.life.Err() != nil ||
		!slices.Contains(printFileExtensions, strings.ToLower(path.Ext(file))) {
		return
	}

	d.mu.Lock()
	entry := d.entries[id]
	d.mu.Unlock()

	if entry == nil {
		return
	}

	listed := d.listedVersion(id, file)
	if listed.size > 0 {
		if _, held := d.heldLayout(listed); held {
			return
		}
	}

	d.walks.Go(func() {
		// A printer that will not describe the file is asked again by the
		// page that wants it, which is told why.
		_, _, _ = d.readThumbnail(lane.WithBackground(d.life, lane.NewBackground()), entry, file, listed)
	})
}
