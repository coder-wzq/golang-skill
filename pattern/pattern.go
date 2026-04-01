// Package pattern 提供 Go 常用设计模式实现。
// 包含：
//   1. Singleton — 单例模式（sync.Once）
//   2. Options — 选项模式（函数式选项）
//   3. Builder — 建造者模式
//   4. Observer — 观察者模式
//   5. Strategy — 策略模式
//   6. Chain — 责任链模式
//   7. Decorator — 装饰器模式
package pattern

import (
	"fmt"
	"sync"
)

// ============================
// 1. Singleton — 单例模式
// ============================
// Go 使用 sync.Once 实现线程安全的单例，比双重检查锁更简洁

type singleton struct {
	Config map[string]string
}

var (
	instance *singleton
	once     sync.Once
)

// GetInstance 获取单例实例
func GetInstance() *singleton {
	once.Do(func() {
		instance = &singleton{
			Config: map[string]string{
				"env": "production",
			},
		}
	})
	return instance
}

// ============================
// 2. Options — 选项模式
// ============================
// 通过函数式选项优雅处理大量可选参数
// 适用于：构造函数参数过多、配置项可选的场景

// Server 配置示例
type Server struct {
	host    string
	port    int
	timeout int
	maxConn int
	debug   bool
}

// Option 选项函数类型
type Option func(*Server)

// WithHost 设置主机
func WithHost(host string) Option {
	return func(s *Server) {
		s.host = host
	}
}

// WithPort 设置端口
func WithPort(port int) Option {
	return func(s *Server) {
		s.port = port
	}
}

// WithTimeout 设置超时
func WithTimeout(seconds int) Option {
	return func(s *Server) {
		s.timeout = seconds
	}
}

// WithMaxConn 设置最大连接数
func WithMaxConn(max int) Option {
	return func(s *Server) {
		s.maxConn = max
	}
}

// WithDebug 开启调试
func WithDebug() Option {
	return func(s *Server) {
		s.debug = true
	}
}

// NewServer 创建 Server，通过选项模式配置
func NewServer(opts ...Option) *Server {
	// 默认值
	s := &Server{
		host:    "0.0.0.0",
		port:    8080,
		timeout: 30,
		maxConn: 1000,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ============================
// 3. Builder — 建造者模式
// ============================

// QueryBuilder SQL 查询建造者
type QueryBuilder struct {
	table   string
	columns []string
	where   []string
	orderBy string
	limit   int
	offset  int
	args    []any
}

func NewQuery(table string) *QueryBuilder {
	return &QueryBuilder{table: table}
}

func (b *QueryBuilder) Select(columns ...string) *QueryBuilder {
	b.columns = columns
	return b
}

func (b *QueryBuilder) Where(condition string, args ...any) *QueryBuilder {
	b.where = append(b.where, condition)
	b.args = append(b.args, args...)
	return b
}

func (b *QueryBuilder) OrderBy(order string) *QueryBuilder {
	b.orderBy = order
	return b
}

func (b *QueryBuilder) Limit(limit int) *QueryBuilder {
	b.limit = limit
	return b
}

func (b *QueryBuilder) Offset(offset int) *QueryBuilder {
	b.offset = offset
	return b
}

func (b *QueryBuilder) Build() (string, []any) {
	sql := "SELECT "
	if len(b.columns) == 0 {
		sql += "* "
	} else {
		for i, col := range b.columns {
			if i > 0 {
				sql += ", "
			}
			sql += col
		}
		sql += " "
	}
	sql += "FROM " + b.table

	if len(b.where) > 0 {
		sql += " WHERE "
		for i, cond := range b.where {
			if i > 0 {
				sql += " AND "
			}
			sql += cond
		}
	}

	if b.orderBy != "" {
		sql += " ORDER BY " + b.orderBy
	}
	if b.limit > 0 {
		sql += " LIMIT ?"
		b.args = append(b.args, b.limit)
	}
	if b.offset > 0 {
		sql += " OFFSET ?"
		b.args = append(b.args, b.offset)
	}

	return sql, b.args
}

// ============================
// 4. Observer — 观察者模式
// ============================

// Event 事件
type Event struct {
	Type string
	Data any
}

// Observer 观察者接口
type Observer interface {
	OnEvent(Event)
}

// EventBus 事件总线
type EventBus struct {
	mu        sync.RWMutex
	observers map[string][]Observer
}

func NewEventBus() *EventBus {
	return &EventBus{observers: make(map[string][]Observer)}
}

func (eb *EventBus) Subscribe(eventType string, obs Observer) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.observers[eventType] = append(eb.observers[eventType], obs)
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	for _, obs := range eb.observers[event.Type] {
		obs.OnEvent(event)
	}
}

// ============================
// 5. Strategy — 策略模式
// ============================

// SortStrategy 排序策略接口
type SortStrategy interface {
	Sort([]int) []int
}

// BubbleSort 冒泡排序
type BubbleSort struct{}

func (s BubbleSort) Sort(data []int) []int {
	n := len(data)
	result := make([]int, n)
	copy(result, data)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if result[j] > result[j+1] {
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}
	return result
}

// QuickSort 快速排序
type QuickSort struct{}

func (s QuickSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	quickSort(result, 0, len(result)-1)
	return result
}

func quickSort(data []int, low, high int) {
	if low < high {
		p := partition(data, low, high)
		quickSort(data, low, p-1)
		quickSort(data, p+1, high)
	}
}

func partition(data []int, low, high int) int {
	pivot := data[high]
	i := low - 1
	for j := low; j < high; j++ {
		if data[j] <= pivot {
			i++
			data[i], data[j] = data[j], data[i]
		}
	}
	data[i+1], data[high] = data[high], data[i+1]
	return i + 1
}

// Sorter 使用策略的排序器
type Sorter struct {
	strategy SortStrategy
}

func NewSorter(strategy SortStrategy) *Sorter {
	return &Sorter{strategy: strategy}
}

func (s *Sorter) SetStrategy(strategy SortStrategy) {
	s.strategy = strategy
}

func (s *Sorter) Sort(data []int) []int {
	return s.strategy.Sort(data)
}

// ============================
// 6. Chain — 责任链模式
// ============================

// Handler 处理器接口
type Handler interface {
	SetNext(Handler) Handler
	Handle(request any) (response any, err error)
}

// BaseHandler 基础处理器（链式调用）
type BaseHandler struct {
	next Handler
}

func (h *BaseHandler) SetNext(next Handler) Handler {
	h.next = next
	return next
}

func (h *BaseHandler) HandleNext(request any) (any, error) {
	if h.next != nil {
		return h.next.Handle(request)
	}
	return nil, nil
}

// AuthMiddleware 认证处理器
type AuthMiddleware struct {
	BaseHandler
}

func (m *AuthMiddleware) Handle(request any) (response any, err error) {
	// 模拟认证检查
	if req, ok := request.(map[string]any); ok {
		if _, hasToken := req["token"]; !hasToken {
			return nil, fmt.Errorf("authentication required")
		}
	}
	return m.HandleNext(request)
}

// LoggingMiddleware 日志处理器
type LoggingMiddleware struct {
	BaseHandler
	logs []string
}

func (m *LoggingMiddleware) Handle(request any) (response any, err error) {
	m.logs = append(m.logs, fmt.Sprintf("request: %v", request))
	return m.HandleNext(request)
}

// ============================
// 7. Decorator — 装饰器模式
// ============================

// DataService 数据服务接口
type DataService interface {
	Get(key string) (string, error)
}

// DataServiceFunc 函数式实现 DataService
type DataServiceFunc func(key string) (string, error)

func (f DataServiceFunc) Get(key string) (string, error) {
	return f(key)
}

// CacheDecorator 缓存装饰器
type CacheDecorator struct {
	inner DataService
	cache map[string]string
	mu    sync.RWMutex
}

func WithCache(inner DataService) *CacheDecorator {
	return &CacheDecorator{
		inner: inner,
		cache: make(map[string]string),
	}
}

func (d *CacheDecorator) Get(key string) (string, error) {
	d.mu.RLock()
	if val, ok := d.cache[key]; ok {
		d.mu.RUnlock()
		return val, nil
	}
	d.mu.RUnlock()

	val, err := d.inner.Get(key)
	if err != nil {
		return "", err
	}

	d.mu.Lock()
	d.cache[key] = val
	d.mu.Unlock()

	return val, nil
}

// LogDecorator 日志装饰器
type LogDecorator struct {
	inner   DataService
	logFunc func(format string, args ...any)
}

func WithLog(inner DataService, logFunc func(string, ...any)) *LogDecorator {
	return &LogDecorator{inner: inner, logFunc: logFunc}
}

func (d *LogDecorator) Get(key string) (string, error) {
	d.logFunc("Get(%s) called", key)
	val, err := d.inner.Get(key)
	if err != nil {
		d.logFunc("Get(%s) error: %v", key, err)
	} else {
		d.logFunc("Get(%s) = %s", key, val)
	}
	return val, err
}
