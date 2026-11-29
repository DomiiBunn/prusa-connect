package app

// One question about one file on one printer, shared by everybody who asks
// it at once: a page, the thumbnail walk and the warm-up of a running print.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/internal/kernel/lane"
	"github.com/prusa3d/prusa-connect/internal/printfile"
	"github.com/prusa3d/prusa-connect/sdk/connectorapi"
)

// readThumbnail asks the printer about one file and keeps the picture it
// carries under the version the printer reported. A file that carries none is
// kept as an empty preview, so that version is not asked about again. A folder
// is kept as nothing, because it has no version.
//
// A printer answers one command at a time, and a picture takes it seconds. A
// page of them asked for at once would keep a person's own command behind all
// of them, past its budget. So the questions go one at a time and a command
// waits behind one picture at most. The walk and the route both come here.
//
// listed is the version the held listing gave the file, or nothing. A printer
// can name a file's time a second off what its listing said, because FAT keeps
// time in two-second steps. So the picture is kept under the listed version
// too when the answer names the same length within that step. Without it, the
// walk and Files would ask about such a file on every visit.
func (d *devices) readThumbnail(
	ctx context.Context, entry *device, path string, listed previewKey,
) (connectorapi.File, *printfile.Thumbnail, error) {
	read, own := d.joinRead(ctx, entry.id+"\x00"+strings.TrimPrefix(path, "/"))

	if own != nil {
		d.walks.Go(func() {
			defer close(read.done)

			read.file, read.picture, read.err = d.askAboutFile(own, entry, path, listed)
		})
	}

	select {
	case <-read.done:
		d.leaveRead(read)

		return read.file, read.picture, read.err
	case <-ctx.Done():
		d.leaveRead(read)

		return connectorapi.File{}, nil, fmt.Errorf("waiting to ask about %s: %w", path, ctx.Err())
	}
}

// sharedReadBudget bounds one question about a file that several callers
// share. A printer reading a large file off its USB stick while it prints can
// take tens of seconds, and a printer that never answers must not hold the
// question for ever.
const sharedReadBudget = 2 * time.Minute

// sharedRead is one question about one file on one printer, and the callers
// waiting on it. The answer fields are written once, before done closes.
type sharedRead struct {
	key        string
	done       chan struct{}
	cancel     context.CancelFunc
	background *lane.Background
	waiting    int

	file    connectorapi.File
	picture *printfile.Thumbnail
	err     error
}

// joinRead counts one more caller on the question about key. The first caller
// is handed the context to ask it on, and every later one nil. A question whose callers all
// left was taken out of the table when it was cancelled, so a caller never
// joins a question nobody will answer.
//
// The question runs on a context of its own, so a page that is closed does
// not take the answer from the warm-up waiting beside it. It keeps the first
// caller's values, the lane among them, and none of its cancellation. It ends
// when the last caller leaves, when the plane closes, or after
// sharedReadBudget.
//
// The first caller's lane is the question's. A person who joins a question
// the warm-up or the thumbnail walk asked in the background lane promotes it,
// as the listing reads do, so the page does not wait behind background work.
func (d *devices) joinRead(ctx context.Context, key string) (*sharedRead, context.Context) {
	d.readsMu.Lock()
	defer d.readsMu.Unlock()

	if d.reads == nil {
		d.reads = map[string]*sharedRead{}
	}

	if read, asked := d.reads[key]; asked {
		read.waiting++

		if lane.BackgroundOf(ctx) == nil {
			read.background.Promote()
		}

		return read, nil
	}

	own, cancel := context.WithTimeout(context.WithoutCancel(ctx), sharedReadBudget)
	closing := context.AfterFunc(d.life, cancel)

	read := &sharedRead{
		key: key, done: make(chan struct{}), background: lane.BackgroundOf(ctx), waiting: 1,
		cancel: func() {
			closing()
			cancel()
		},
	}
	d.reads[key] = read

	return read, own
}

// leaveRead counts one caller off a question. The last one to leave takes it
// out of the table and ends it, whether it was answered or nobody wants it
// now.
func (d *devices) leaveRead(read *sharedRead) {
	d.readsMu.Lock()

	read.waiting--
	last := read.waiting == 0

	if last && d.reads[read.key] == read {
		delete(d.reads, read.key)
	}

	d.readsMu.Unlock()

	if last {
		read.cancel()
	}
}
