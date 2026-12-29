package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/domain"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type Browser interface {
	Capture(context.Context, string, string, domain.Capture) ([]byte, error)
	Signal(context.Context, string, string, string, string) error
}

// A disconnected caller can no longer receive a result. Keep only the
// already admitted native exchange alive long enough to collect evidence.
func dispatchCapture(ctx context.Context, db *store.Store, host Browser, a store.Subject, grant string, request domain.Capture) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ErrUnknown
	}
	deadline := time.Unix(request.Deadline, 0)
	if parent, ok := ctx.Deadline(); ok && parent.Before(deadline) {
		deadline = parent
	}
	native, release := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer release()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		signal, cancel := context.WithTimeout(native, 8*time.Second)
		defer cancel()
		op, e := db.Control(signal, a, grant, request.Operation, store.RequestCancel)
		if e != nil || op.State != "cancel_requested" || op.Session != request.Session {
			return
		}
		_ = host.Signal(signal, a.Instance, a.Generation, op.Session, op.ID)
	})
	data, err := host.Capture(native, a.Instance, a.Generation, request)
	if !stop() {
		<-done
	}
	return data, err
}

type Receipt struct {
	Version  int    `json:"version"`
	ID       string `json:"operation"`
	Session  string `json:"session"`
	Revision int64  `json:"revision"`
	Input    string `json:"input_digest"`
	State    string `json:"state"`
	Digest   string `json:"digest,omitempty"`
	MIME     string `json:"mime,omitempty"`
	Size     int    `json:"size,omitempty"`
}

func digest(raw []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(raw)) }
func CaptureScope(label string) store.Scope {
	data, _ := json.Marshal(map[string]string{"label": label})
	return store.Scope{Mode: "B", Capability: "browser.capture", Digest: digest(data)}
}
func validPage(raw []byte, label string) bool {
	if len(raw) > 1<<20 {
		return false
	}
	cfg, e := jpeg.DecodeConfig(bytes.NewReader(raw))
	if e != nil || cfg.Width < 512 || cfg.Height < 32 || cfg.Width > 4096 || cfg.Height > 4096 {
		return false
	}
	img, e := jpeg.Decode(bytes.NewReader(raw))
	if e != nil {
		return false
	}
	sum := sha256.Sum256([]byte(label))
	for i := 0; i < 32; i++ {
		r, g, b, _ := img.At(16*i+8, 16).RGBA()
		if sum[i/8]&(128>>(i%8)) != 0 {
			if r < 55000 || g < 55000 || b < 55000 {
				return false
			}
		} else if r > 10000 || g > 10000 || b > 10000 {
			return false
		}
	}
	return true
}
func load(root, hash string) ([]byte, error) {
	if !regexp.MustCompile("^sha256:[a-f0-9]{64}$").MatchString(hash) {
		return nil, ErrUnknown
	}
	f, e := os.OpenFile(filepath.Join(root, hash[7:]), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, ErrUnknown
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return nil, ErrUnknown
	}
	data, e := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if e != nil || len(data) > 1<<20 || digest(data) != hash {
		return nil, ErrUnknown
	}
	return data, nil
}
func persist(root string, data []byte) (string, error) {
	hash := digest(data)
	f, e := os.CreateTemp(root, "capture-")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return "", ErrUnknown
	}
	if e = os.Link(f.Name(), filepath.Join(root, hash[7:])); e != nil && !os.IsExist(e) {
		return "", e
	}
	dir, e := os.Open(root)
	if e != nil {
		return "", e
	}
	defer dir.Close()
	if e = dir.Sync(); e != nil {
		return "", e
	}
	_, e = load(root, hash)
	return hash, e
}

func Capture(ctx context.Context, db *store.Store, host Browser, root string, a store.Subject, grant, op, label string, deadline int64) (Receipt, error) {
	var zero Receipt
	if !regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$").MatchString(label) {
		return zero, store.ErrDenied
	}
	st, e := os.Lstat(root)
	if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return zero, ErrUnknown
	}
	id, expires, bound, e := db.LookupSession(ctx, a, grant)
	if e != nil || !bound {
		return zero, store.ErrDenied
	}
	in := store.Intent{ID: op, Session: id, Scope: CaptureScope(label), Deadline: deadline}
	record, fresh, e := db.BeginOperation(ctx, a, in)
	if e != nil {
		return zero, e
	}
	if fresh {
		request := domain.Capture{Protocol: 1, Session: id, Binding: binding(a, grant, id, expires), Expires: expires, Action: in.Scope.Capability, Operation: op, Deadline: deadline, Label: label}
		data, err := dispatchCapture(ctx, db, host, a, grant, request)
		record.State = "unknown"
		if err == domain.ErrCancelled {
			record.State = "cancelled"
		} else if err == nil && time.Now().Unix() < deadline {
			record.State = "failed"
			if validPage(data, label) {
				record.Result, err = persist(root, data)
				if err == nil {
					record.State = "completed"
				} else {
					record.State = "unknown"
					record.Result = ""
				}
			}
		}
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if db.FinishOperation(finish, in, record.State, record.Result) != nil {
			return zero, ErrUnknown
		}
	}
	if e = db.Authorize(ctx, a, id, in.Scope); e != nil {
		return zero, e
	}
	r := Receipt{Version: 1, ID: op, Session: id, Revision: a.Revision, Input: in.Scope.Digest, State: record.State}
	if record.State == "completed" {
		data, e := load(root, record.Result)
		if e != nil || !validPage(data, label) {
			return zero, ErrUnknown
		}
		r.Digest = record.Result
		r.Size = len(data)
		r.MIME = "image/jpeg"
	}
	return r, nil
}

// DeliverCapture rechecks a private artifact before returning it to the scoped service.
func DeliverCapture(root string, r Receipt) ([]byte, error) {
	if r.State != "completed" {
		return nil, nil
	}
	data, e := load(root, r.Digest)
	if e != nil || len(data) != r.Size {
		return nil, ErrUnknown
	}
	return data, nil
}
