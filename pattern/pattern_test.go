package pattern

import (
	"fmt"
	"sync"
	"testing"
)

// ============================
// Singleton Tests
// ============================

func TestSingleton(t *testing.T) {
	// 并发获取单例，确保是同一实例
	var wg sync.WaitGroup
	instances := make([]*singleton, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			instances[idx] = GetInstance()
		}(i)
	}
	wg.Wait()

	for i := 1; i < 100; i++ {
		if instances[i] != instances[0] {
			t.Error("instances should be the same")
		}
	}
}

// ============================
// Options Tests
// ============================

func TestNewServer_Defaults(t *testing.T) {
	s := NewServer()
	if s.host != "0.0.0.0" || s.port != 8080 {
		t.Errorf("defaults: host=%s port=%d", s.host, s.port)
	}
}

func TestNewServer_WithOptions(t *testing.T) {
	s := NewServer(
		WithHost("127.0.0.1"),
		WithPort(3000),
		WithTimeout(60),
		WithDebug(),
	)
	if s.host != "127.0.0.1" || s.port != 3000 || s.timeout != 60 || !s.debug {
		t.Errorf("options: %+v", s)
	}
}

// ============================
// Builder Tests
// ============================

func TestQueryBuilder(t *testing.T) {
	sql, args := NewQuery("users").
		Select("id", "name", "email").
		Where("age > ?", 18).
		Where("status = ?", "active").
		OrderBy("created_at DESC").
		Limit(10).
		Offset(20).
		Build()

	expected := "SELECT id, name, email FROM users WHERE age > ? AND status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?"
	if sql != expected {
		t.Errorf("SQL:\n  got:  %s\n  want: %s", sql, expected)
	}
	if len(args) != 4 {
		t.Errorf("args = %v, want 4 elements", args)
	}
}

// ============================
// Observer Tests
// ============================

type testObserver struct {
	received []Event
}

func (o *testObserver) OnEvent(e Event) {
	o.received = append(o.received, e)
}

func TestEventBus(t *testing.T) {
	bus := NewEventBus()
	obs1 := &testObserver{}
	obs2 := &testObserver{}

	bus.Subscribe("user.created", obs1)
	bus.Subscribe("user.created", obs2)
	bus.Subscribe("order.placed", obs1)

	bus.Publish(Event{Type: "user.created", Data: "Tom"})

	if len(obs1.received) != 1 {
		t.Errorf("obs1 received %d events, want 1", len(obs1.received))
	}
	if len(obs2.received) != 1 {
		t.Errorf("obs2 received %d events, want 1", len(obs2.received))
	}
}

// ============================
// Strategy Tests
// ============================

func TestStrategy(t *testing.T) {
	data := []int{5, 3, 1, 4, 2}
	expected := []int{1, 2, 3, 4, 5}

	// 使用冒泡排序
	sorter := NewSorter(BubbleSort{})
	got := sorter.Sort(data)
	for i, v := range got {
		if v != expected[i] {
			t.Errorf("BubbleSort()[%d] = %d, want %d", i, v, expected[i])
		}
	}

	// 切换为快速排序
	sorter.SetStrategy(QuickSort{})
	got = sorter.Sort(data)
	for i, v := range got {
		if v != expected[i] {
			t.Errorf("QuickSort()[%d] = %d, want %d", i, v, expected[i])
		}
	}
}

// ============================
// Chain Tests
// ============================

func TestChain(t *testing.T) {
	auth := &AuthMiddleware{}
	log := &LoggingMiddleware{}

	// log -> auth
	log.SetNext(auth)

	// 缺少 token
	_, err := log.Handle(map[string]any{})
	if err == nil {
		t.Error("should fail without token")
	}

	// 有 token
	resp, err := log.Handle(map[string]any{"token": "abc"})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if resp != nil {
		t.Errorf("response = %v, want nil", resp)
	}
}

// ============================
// Decorator Tests
// ============================

func TestCacheDecorator(t *testing.T) {
	callCount := 0
	base := DataServiceFunc(func(key string) (string, error) {
		callCount++
		return fmt.Sprintf("value_%s", key), nil
	})

	cached := WithCache(base)

	// 第一次调用
	val, err := cached.Get("key1")
	if err != nil || val != "value_key1" {
		t.Errorf("first call: val=%s err=%v", val, err)
	}

	// 第二次调用（应该走缓存）
	val, err = cached.Get("key1")
	if err != nil || val != "value_key1" {
		t.Errorf("second call: val=%s err=%v", val, err)
	}

	if callCount != 1 {
		t.Errorf("callCount = %d, want 1 (cache not working)", callCount)
	}
}

func TestLogDecorator(t *testing.T) {
	var logs []string
	base := DataServiceFunc(func(key string) (string, error) {
		return "value", nil
	})

	logged := WithLog(base, func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	})

	logged.Get("test")

	if len(logs) < 2 {
		t.Errorf("logs = %v, want >= 2 entries", logs)
	}
}

// ============================
// 组合装饰器
// ============================

func TestCombinedDecorators(t *testing.T) {
	base := DataServiceFunc(func(key string) (string, error) {
		return "data", nil
	})

	// 先缓存，再日志
	var logs []string
	service := WithLog(WithCache(base), func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	})

	service.Get("key")
	service.Get("key") // 命中缓存

	// 日志装饰器仍然会记录两次调用
	if len(logs) < 2 {
		t.Errorf("logs count = %d", len(logs))
	}
}
