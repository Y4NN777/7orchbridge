package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type native interface {
	Action(context.Context, string, string, string) (docker.Status, error)
	ProjectSetting(context.Context, string, string, *bool) (bool, error)
}

func lockInstance(dir, id string) (func(), error) {
	if !regexp.MustCompile("^[a-z][a-z0-9-]{0,39}$").MatchString(id) {
		return nil, docker.ErrInvalid
	}
	if os.MkdirAll(dir, 0700) != nil {
		return nil, docker.ErrUnavailable
	}
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return nil, docker.ErrUnavailable
	}
	f, e := os.OpenFile(filepath.Join(dir, id+".lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, docker.ErrUnavailable
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil, docker.ErrConflict
	}
	return func() { f.Close() }, nil
}

func configure(ctx context.Context, path string, host native, id string, args []string) (store.Configuration, error) {
	var zero store.Configuration
	if len(args) != 1 && len(args) != 3 {
		return zero, docker.ErrInvalid
	}
	gen := args[0]
	var desired *bool
	var expected int64
	if len(args) == 3 {
		n, e := strconv.ParseInt(args[1], 10, 64)
		if e != nil || n < 0 || strconv.FormatInt(n, 10) != args[1] || (args[2] != "true" && args[2] != "false") {
			return zero, docker.ErrInvalid
		}
		expected = n
		v := args[2] == "true"
		desired = &v
	}
	s, e := host.Action(ctx, "inspect", id, docker.QualifiedImage)
	if e != nil {
		return zero, e
	}
	if gen != s.Generation {
		return zero, docker.ErrConflict
	}
	if !s.Running {
		return zero, docker.ErrUnhealthy
	}
	db, e := store.Open(path)
	if e != nil {
		return zero, docker.ErrUnavailable
	}
	defer db.Close()
	c, e := db.Current(ctx, id, gen)
	if e != nil {
		return zero, docker.ErrUnavailable
	}
	if desired != nil {
		c, e = db.BeginChange(ctx, id, gen, expected, *desired)
		if e == store.ErrConflict {
			return zero, docker.ErrConflict
		}
		if e != nil {
			return zero, docker.ErrUnavailable
		}
	}
	actual, e := host.ProjectSetting(ctx, id, gen, desired)
	if e != nil {
		if desired != nil {
			return zero, docker.ErrUnknown
		}
		return zero, e
	}
	report, e := db.Observe(ctx, id, gen, c.Revision, actual)
	if e != nil {
		return zero, docker.ErrUnknown
	}
	return report, nil
}
