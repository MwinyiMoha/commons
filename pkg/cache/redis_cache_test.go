package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testClient struct {
	mu    sync.RWMutex
	store map[string][]byte
	ttl   map[string]time.Time
}

func newTestClient() *testClient {
	return &testClient{
		store: make(map[string][]byte),
		ttl:   make(map[string]time.Time),
	}
}

func (f *testClient) Set(ctx context.Context, key string, val any, ttl time.Duration) *redis.StatusCmd {
	f.mu.Lock()
	defer f.mu.Unlock()

	b := val.([]byte)
	f.store[key] = b

	if ttl > 0 {
		f.ttl[key] = time.Now().Add(ttl)
	}

	cmd := redis.NewStatusCmd(ctx)
	cmd.SetVal("OK")
	return cmd
}

func (f *testClient) Get(ctx context.Context, key string) *redis.StringCmd {
	f.mu.Lock()
	defer f.mu.Unlock()

	cmd := redis.NewStringCmd(ctx)

	if exp, ok := f.ttl[key]; ok && time.Now().After(exp) {
		delete(f.store, key)
		cmd.SetErr(redis.Nil)
		return cmd
	}

	val, ok := f.store[key]
	if !ok {
		cmd.SetErr(redis.Nil)
		return cmd
	}

	cmd.SetVal(string(val))
	return cmd
}

func (f *testClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, k := range keys {
		delete(f.store, k)
		delete(f.ttl, k)
	}

	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(int64(len(keys)))
	return cmd
}

func TestRedisCache_SetGet(t *testing.T) {
	c := NewRedisCache(newTestClient())

	type User struct {
		Name string
	}

	err := c.Set(context.Background(), "u1", User{Name: "alice"}, time.Minute)
	require.NoError(t, err)

	var out User
	found, err := c.Get(context.Background(), "u1", &out)

	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "alice", out.Name)
}

func TestRedisCache_Miss(t *testing.T) {
	c := NewRedisCache(newTestClient())

	var out string
	found, err := c.Get(context.Background(), "missing", &out)

	require.NoError(t, err)
	assert.False(t, found)
}

func TestRedisCache_TTL(t *testing.T) {
	c := NewRedisCache(newTestClient())

	err := c.Set(context.Background(), "k", "v", 50*time.Millisecond)
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	var out string
	found, err := c.Get(context.Background(), "k", &out)

	require.NoError(t, err)
	assert.False(t, found)
}

func TestRedisCache_Delete(t *testing.T) {
	c := NewRedisCache(newTestClient())

	_ = c.Set(context.Background(), "k", "v", time.Minute)
	require.NoError(t, c.Delete(context.Background(), "k"))

	var out string
	found, _ := c.Get(context.Background(), "k", &out)

	assert.False(t, found)
}

func TestRedisCache_PrefixIsolation(t *testing.T) {
	f := newTestClient()

	c1 := NewRedisCache(f, WithPrefix("a"))
	c2 := NewRedisCache(f, WithPrefix("b"))

	_ = c1.Set(context.Background(), "key", "v1", time.Minute)
	_ = c2.Set(context.Background(), "key", "v2", time.Minute)

	var v1, v2 string
	c1.Get(context.Background(), "key", &v1)
	c2.Get(context.Background(), "key", &v2)

	assert.NotEqual(t, v1, v2)
}

type testCodec struct{}

func (testCodec) Marshal(v any) ([]byte, error) {
	return []byte("x"), nil
}
func (testCodec) Unmarshal(b []byte, v any) error {
	*(v.(*string)) = string(b)
	return nil
}

func TestRedisCache_CustomCodec(t *testing.T) {
	c := NewRedisCache(
		newTestClient(),
		WithCodec(testCodec{}),
	)

	_ = c.Set(context.Background(), "k", "ignored", time.Minute)

	var out string
	c.Get(context.Background(), "k", &out)

	assert.Equal(t, "x", out)
}

func TestRedisCache_Get_CorruptedData(t *testing.T) {
	tc := newTestClient()

	tc.store["k"] = []byte("{invalid json")
	c := NewRedisCache(tc)

	var out map[string]any
	_, err := c.Get(context.Background(), "k", &out)

	require.Error(t, err)
}
