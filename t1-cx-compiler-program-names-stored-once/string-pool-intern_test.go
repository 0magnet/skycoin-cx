package stringpool

import (
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
)

func stringPoolTestNew() *StringPool {
	pool := &StringPool{}
	pool.StringPoolInit(4, 16)
	return pool
}

var stringPoolTestCases = map[string]func(pool *StringPool){
	"intern frozen": func(pool *StringPool) {
		pool.StringPoolFreeze()
		pool.StringPoolIntern([]byte("x"))
	},
	"bytes tag": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGidMake(1, 0) ^ 1<<56)
	},
	"bytes index": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGidMake(1, 1))
	},
	"bytes generation": func(pool *StringPool) {
		pool.StringPoolIntern([]byte("x"))
		pool.StringPoolBytes(StringGidMake(2, 0))
	},
	"bytes negative": func(pool *StringPool) {
		pool.StringPoolBytes(-1)
	},
}

var stringPoolTestWants = map[string]string{
	"intern frozen":    "on a frozen pool",
	"bytes tag":        "has type tag 0xe, want 0xf",
	"bytes index":      "has index 1, Cap is 1",
	"bytes generation": "has generation 0x2, want 0x1",
	"bytes negative":   "is nil or negative",
}

// The compiler interns only before the run freezes the pool and reads only
// the Gids it interned, so no program reaches these asserts.
func TestUnreachableAssertStringPool(t *testing.T) {
	for name, poolCall := range stringPoolTestCases {
		t.Run(name, func(t *testing.T) {
			pool, run := stringPoolTestNew(), &assert.RunInvariantState{}
			pool.StringPoolRunInvariant = run
			func() {
				defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {})
				poolCall(pool)
			}()
			if failure := run.RunInvariantStateFailure.Load(); failure == nil || !strings.Contains(failure.Error(), stringPoolTestWants[name]) {
				t.Errorf("the failure is %v, want %q", failure, stringPoolTestWants[name])
			}
		})
	}
}

// BenchmarkStringPoolInternTextExisting measures an intern of a string the
// pool holds and a read of its text. Neither is on a run path, as a run
// freezes the program pool, so this reports them rather than enforcing them.
func BenchmarkStringPoolInternTextExisting(b *testing.B) {
	pool := stringPoolTestNew()
	name := []byte("a.longer.package.name")
	gid := pool.StringPoolIntern(name)
	b.ReportAllocs()
	for b.Loop() {
		pool.StringPoolIntern(name)
		_ = pool.StringPoolText(gid)
	}
}
