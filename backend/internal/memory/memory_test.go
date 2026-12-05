package memory

import (
	"io/fs"
	"testing"
)

func TestDetect(t *testing.T) {
	const meminfo = "MemTotal:        2097152 kB\nMemFree:          100 kB\n"
	for _, c := range []struct {
		name  string
		files map[string]string
		want  int64
	}{
		{"container limit", map[string]string{"/sys/fs/cgroup/memory.max": "268435456\n", "/proc/meminfo": meminfo}, 256 * mib},
		{"no limit", map[string]string{"/sys/fs/cgroup/memory.max": "max\n", "/proc/meminfo": meminfo}, 2048 * mib},
		{"cgroup v1 unlimited", map[string]string{"/sys/fs/cgroup/memory/memory.limit_in_bytes": "9223372036854771712\n", "/proc/meminfo": meminfo}, 2048 * mib},
		{"not Linux", nil, 0},
	} {
		got := detect(func(p string) ([]byte, error) {
			if s, ok := c.files[p]; ok {
				return []byte(s), nil
			}
			return nil, fs.ErrNotExist
		})
		if got != c.want {
			t.Errorf("%s: detect = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestFor(t *testing.T) {
	for _, c := range []struct {
		mib    int64
		hashes int
		small  bool
	}{
		{0, 16, false},
		{128, 1, true},
		{256, 1, true},
		{512, 2, true},
		{768, 3, true},
		{1024, 4, true},
		{2048, 8, false},
		{65536, 16, false},
	} {
		p := For(c.mib*mib, 16)
		if p.Hashes != c.hashes || p.Small != c.small || (p.SoftLimit > 0) != c.small {
			t.Errorf("For(%d MiB) = %+v, want %d hashes, small %v", c.mib, p, c.hashes, c.small)
		}
	}
}
