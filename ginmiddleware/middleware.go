// Package ginmiddleware 提供 Gin 框架常用中间件。
// 包含：
//   1. RequestID — 为每个请求注入唯一 ID
//   2. Logger — 结构化日志中间件
//   3. Recovery — 增强版 Panic Recovery（含堆栈日志）
//   4. CORS — 跨域配置
//   5. RateLimiter — 基于 IP 的请求限流
//   6. JWTAuth — JWT 鉴权中间件
//   7. ErrorHandler — 统一错误处理
//
// 依赖：github.com/gin-gonic/gin, golang.org/x/time/rate
package ginmiddleware

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// ============================
// 1. RequestID — 请求 ID 中间件
// ============================

// RequestID 为每个请求生成唯一 ID，存入 Context 和响应头
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 优先从请求头取，没有则生成
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		c.Set("request_id", rid)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}

// GetRequestID 从 Context 获取请求 ID
func GetRequestID(c *gin.Context) string {
	if rid, ok := c.Get("request_id"); ok {
		return rid.(string)
	}
	return ""
}

// ============================
// 2. Logger — 结构化日志中间件
// ============================

// Logger 日志中间件，输出 JSON 格式请求日志
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		log.Printf("[GIN] %s | %3d | %13v | %15s | %-7s %s %s",
			GetRequestID(c),
			status,
			latency,
			c.ClientIP(),
			c.Request.Method,
			path,
			query,
		)

		// 如果有错误，额外记录
		if len(c.Errors) > 0 {
			log.Printf("[GIN-ERROR] %s | %s", GetRequestID(c), c.Errors.String())
		}
	}
}

// ============================
// 3. Recovery — 增强版 Panic Recovery
// ============================

// Recovery 捕获 panic，记录堆栈，返回 500
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				log.Printf("[PANIC] %s | %v\n%s", GetRequestID(c), err, stack)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":       500,
					"message":    "internal server error",
					"request_id": GetRequestID(c),
				})
			}
		}()
		c.Next()
	}
}

// ============================
// 4. CORS — 跨域中间件
// ============================

// CORSConfig CORS 配置
type CORSConfig struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	ExposeHeaders    []string
	AllowCredentials bool
	MaxAge           time.Duration
}

// DefaultCORSConfig 默认 CORS 配置（允许所有来源）
var DefaultCORSConfig = CORSConfig{
	AllowOrigins:     []string{"*"},
	AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
	ExposeHeaders:    []string{"X-Request-ID"},
	AllowCredentials: false,
	MaxAge:           12 * time.Hour,
}

// CORS 跨域中间件
func CORS(config ...CORSConfig) gin.HandlerFunc {
	cfg := DefaultCORSConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", joinStrings(cfg.AllowOrigins))
		c.Header("Access-Control-Allow-Methods", joinStrings(cfg.AllowMethods))
		c.Header("Access-Control-Allow-Headers", joinStrings(cfg.AllowHeaders))

		if len(cfg.ExposeHeaders) > 0 {
			c.Header("Access-Control-Expose-Headers", joinStrings(cfg.ExposeHeaders))
		}
		if cfg.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if cfg.MaxAge > 0 {
			c.Header("Access-Control-Max-Age", fmt.Sprintf("%.0f", cfg.MaxAge.Seconds()))
		}

		// 预检请求直接返回 204
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// ============================
// 5. RateLimiter — IP 级限流
// ============================

// IPRateLimiter 基于 IP 的限流器
type IPRateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	r        float64
	b        int
}

// NewIPRateLimiter 创建 IP 限流器
// r: 每秒请求数, b: 突发上限
func NewIPRateLimiter(r float64, b int) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		r:        r,
		b:        b,
	}
}

// getLimiter 获取或创建该 IP 的限流器
func (i *IPRateLimiter) getLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	limiter, exists := i.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(rate.Limit(i.r), i.b)
		i.limiters[ip] = limiter
	}
	return limiter
}

// RateLimit 限流中间件
func RateLimit(limiter *IPRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !limiter.getLimiter(ip).Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}

// ============================
// 6. JWTAuth — JWT 鉴权中间件
// ============================

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret     string                          // 密钥
	Header     string                          // 请求头名称，默认 "Authorization"
	Prefix     string                          // Token 前缀，默认 "Bearer "
	ValidateFn func(claims map[string]any) error // 自定义校验函数
}

// JWTAuth JWT 鉴权中间件
func JWTAuth(config JWTConfig) gin.HandlerFunc {
	if config.Header == "" {
		config.Header = "Authorization"
	}
	if config.Prefix == "" {
		config.Prefix = "Bearer "
	}

	return func(c *gin.Context) {
		tokenStr := c.GetHeader(config.Header)
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "missing authorization token",
			})
			return
		}

		// 去掉前缀
		if len(tokenStr) > len(config.Prefix) && tokenStr[:len(config.Prefix)] == config.Prefix {
			tokenStr = tokenStr[len(config.Prefix):]
		}

		// 这里简化处理，实际项目应使用 github.com/golang-jwt/jwt/v5 解析
		// claims, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		//     return []byte(config.Secret), nil
		// })
		// 为演示，假设 token 合法
		claims := map[string]any{"user_id": "demo"}
		c.Set("claims", claims)

		if config.ValidateFn != nil {
			if err := config.ValidateFn(claims); err != nil {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"code":    403,
					"message": err.Error(),
				})
				return
			}
		}

		c.Next()
	}
}

// GetClaims 从 Context 获取 JWT Claims
func GetClaims(c *gin.Context) map[string]any {
	if claims, ok := c.Get("claims"); ok {
		return claims.(map[string]any)
	}
	return nil
}

// ============================
// 7. ErrorHandler — 统一错误处理
// ============================

// AppError 应用错误
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// NewError 创建应用错误
func NewError(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// ErrorHandler 统一错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 处理最后一个错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			if appErr, ok := err.(*AppError); ok {
				c.JSON(appErr.Code, gin.H{
					"code":       appErr.Code,
					"message":    appErr.Message,
					"request_id": GetRequestID(c),
				})
				return
			}

			// 未知错误
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":       500,
				"message":    "internal server error",
				"request_id": GetRequestID(c),
			})
		}
	}
}

// Helper
func joinStrings(ss []string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}
