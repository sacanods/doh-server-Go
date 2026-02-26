package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

var (
	// 默认上游 DoH 服务器列表
	upstreams = []string{
		"https://1.0.0.1/dns-query",
		"https://8.8.4.4/dns-query",
		"https://208.67.220.220/dns-query",
		"https://dns.nextdns.io/dns-query",
		"https://doh.opendns.com/dns-query",
		"https://unfiltered.adguard-dns.com/dns-query",
		"https://freedns.controld.com/p0",
		"https://public.dns.iij.jp/dns-query",
		"https://doh.dns.sb/dns-query",
		"https://jp.tiar.app/dns-query",
		"https://dns.dnsguard.pub/dns-query",
		"https://doh.cleanbrowsing.org/doh/security-filter/",
		"https://wikimedia-dns.org/dns-query",
		"https://doh.ffmuc.net/dns-query",
		"https://sky.rethinkdns.com/dns-query",
	}

	cacheTTL   = 10 * time.Minute
	batchSize  = 3
	timeout    = 4 * time.Second
	httpClient *http.Client
	cache      *Cache
)

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Error struct {
		Timestamp int64  `json:"timestamp"`
		Code      int    `json:"code"`
		Message   string `json:"message"`
	} `json:"error"`
}

// Cache 简单的内存缓存
type Cache struct {
	mu    sync.RWMutex
	items map[string]*CacheItem
}

// CacheItem 缓存项
type CacheItem struct {
	Data      []byte
	ExpiresAt time.Time
}

// NewCache 创建新的缓存实例
func NewCache() *Cache {
	c := &Cache{
		items: make(map[string]*CacheItem),
	}
	// 启动清理协程
	go c.cleanup()
	return c
}

// Get 获取缓存
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists || time.Now().After(item.ExpiresAt) {
		return nil, false
	}
	return item.Data, true
}

// Set 设置缓存
func (c *Cache) Set(key string, data []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &CacheItem{
		Data:      data,
		ExpiresAt: time.Now().Add(ttl),
	}
}

// cleanup 定期清理过期缓存
func (c *Cache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

func init() {
	// 初始化 HTTP 客户端
	httpClient = &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	// 初始化缓存
	cache = NewCache()

	// 从环境变量读取配置
	if ttl := os.Getenv("CACHE_TTL"); ttl != "" {
		if seconds, err := strconv.Atoi(ttl); err == nil {
			cacheTTL = time.Duration(seconds) * time.Second
		}
	}
	if bs := os.Getenv("BATCH_SIZE"); bs != "" {
		if size, err := strconv.Atoi(bs); err == nil && size > 0 {
			batchSize = size
		}
	}
	if to := os.Getenv("TIMEOUT"); to != "" {
		if seconds, err := strconv.Atoi(to); err == nil {
			timeout = time.Duration(seconds) * time.Second
		}
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/dns-query", dnsQueryHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/", rootHandler)

	log.Printf("DoH 服务器启动在端口 %s", port)
	log.Printf("配置: 缓存TTL=%v, 批量大小=%d, 超时=%v", cacheTTL, batchSize, timeout)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

// rootHandler 根路径处理器
func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>DoH Server</title></head>
<body>
<h1>DNS-over-HTTPS Server</h1>
<p>Supports RFC 8484 standard DoH query</p>
<p>Endpoint: <code>/dns-query</code></p>
<p>Check: <code>/health</code></p>
</body>
</html>`)
}

// healthHandler 健康检查处理器
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// dnsQueryHandler DoH 查询主处理器
func dnsQueryHandler(w http.ResponseWriter, r *http.Request) {
	// 只允许 GET 和 POST 方法
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		errorJSON(w, http.StatusMethodNotAllowed, "只支持 GET/POST 方法")
		return
	}

	var body []byte
	var extraQuery string
	var err error

	if r.Method == http.MethodGet {
		// GET 请求需要查询参数
		if r.URL.RawQuery == "" {
			errorJSON(w, http.StatusBadRequest, "GET 请求必须包含查询参数")
			return
		}
		extraQuery = "?" + r.URL.RawQuery
	} else {
		// POST 请求读取请求体
		body, err = io.ReadAll(r.Body)
		if err != nil {
			errorJSON(w, http.StatusBadRequest, "无法读取请求体")
			return
		}
		defer r.Body.Close()
	}

	// 生成缓存键
	cacheKey := generateCacheKey(r.Method, extraQuery, body)

	// 检查缓存
	if cached, found := cache.Get(cacheKey); found {
		w.Header().Set("Content-Type", "application/dns-message")
		w.Header().Set("X-Cache", "HIT")
		w.Write(cached)
		return
	}

	// 随机打乱上游服务器顺序
	shuffled := make([]string, len(upstreams))
	copy(shuffled, upstreams)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	// 批量查询上游服务器
	var firstFailure []byte
	for i := 0; i < len(shuffled); i += batchSize {
		end := i + batchSize
		if end > len(shuffled) {
			end = len(shuffled)
		}
		batch := shuffled[i:end]

		result, fallback := queryBatch(r.Context(), batch, r.Method, extraQuery, body)
		if result != nil {
			// 成功获取响应
			cache.Set(cacheKey, result, cacheTTL)
			w.Header().Set("Content-Type", "application/dns-message")
			w.Header().Set("X-Cache", "MISS")
			w.Write(result)
			return
		}
		if fallback != nil && firstFailure == nil {
			firstFailure = fallback
		}
	}

	// 如果有失败的响应，返回它
	if firstFailure != nil {
		cache.Set(cacheKey, firstFailure, cacheTTL)
		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(firstFailure)
		return
	}

	// 所有上游都失败
	errorJSON(w, http.StatusBadGateway, "所有上游 DoH 服务器都失败")
}

// queryBatch 批量查询上游服务器
func queryBatch(ctx context.Context, batch []string, method, extraQuery string, body []byte) ([]byte, []byte) {
	type result struct {
		data       []byte
		isFallback bool
	}

	results := make(chan result, len(batch))
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 并发查询所有上游
	for _, upstream := range batch {
		go func(up string) {
			data := queryUpstream(ctx, up, method, extraQuery, body)
			if data != nil {
				// 检查 DNS RCODE
				rcode := getRCode(data)
				results <- result{
					data:       data,
					isFallback: rcode != 0,
				}
			} else {
				results <- result{data: nil}
			}
		}(upstream)
	}

	// 收集结果
	var firstFailure []byte
	for i := 0; i < len(batch); i++ {
		select {
		case res := <-results:
			if res.data != nil && !res.isFallback {
				// 找到成功的响应
				return res.data, nil
			}
			if res.data != nil && firstFailure == nil {
				firstFailure = res.data
			}
		case <-ctx.Done():
			return nil, firstFailure
		}
	}

	return nil, firstFailure
}

// queryUpstream 查询单个上游服务器
func queryUpstream(ctx context.Context, upstream, method, extraQuery string, body []byte) []byte {
	url := upstream + extraQuery
	var req *http.Request
	var err error

	if method == http.MethodGet {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	} else {
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	}

	if err != nil {
		return nil
	}

	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	return data
}

// getRCode 获取 DNS 响应码
func getRCode(data []byte) int {
	if len(data) < 4 {
		return 2 // SERVFAIL
	}
	return int(data[3] & 0x0F)
}

// generateCacheKey 生成缓存键
func generateCacheKey(method, query string, body []byte) string {
	h := md5.New()
	h.Write([]byte(method + ":" + query + ":"))
	h.Write(body)
	return "doh_" + hex.EncodeToString(h.Sum(nil))
}

// errorJSON 返回 JSON 错误响应
func errorJSON(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	resp := ErrorResponse{}
	resp.Error.Timestamp = time.Now().UnixMilli()
	resp.Error.Code = code
	resp.Error.Message = message

	json.NewEncoder(w).Encode(resp)
}
