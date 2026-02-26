# DNS-over-HTTPS 服务器

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)

[English](README.md) | 简体中文

轻量级 DoH 代理服务器，专为 Google Cloud Platform 优化。

## 特性

✅ 多上游并发查询，首个响应即返回
✅ 内置 15 个公共 DoH 服务器，自动故障转移
✅ 智能内存缓存，减少重复查询延迟
✅ 符合 RFC 8484 标准
✅ 一键部署到 Cloud Run/App Engine
✅ 256Mi 内存即可运行，成本极低

## 快速开始

### 本地测试

```bash
git clone https://github.com/your-username/doh-server-go.git
cd doh-server-go
go run main.go
```

访问 `http://localhost:8080` 查看服务信息。

### 一键部署

```bash
./deploy.sh
```

选择部署目标：
- **Cloud Run**（推荐）：无服务器，按请求计费，每月前 200 万请求免费
- **App Engine**：标准环境，自动扩缩容

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `CACHE_TTL` | `600` | 缓存 TTL（秒） |
| `BATCH_SIZE` | `3` | 并发查询上游数量 |
| `TIMEOUT` | `4` | 单个上游超时（秒） |

## 上游 DNS 分类

⚠️ **重要提示**：内置的上游服务器分为两类，请根据需求编辑 `main.go` 进行选择。

### 🌐 纯净 DNS（无过滤）

不进行任何内容过滤或 DNS 劫持，返回原始解析结果：

```go
"https://1.0.0.1/dns-query",                        // Cloudflare
"https://8.8.4.4/dns-query",                        // Google
"https://208.67.220.220/dns-query",                 // OpenDNS
"https://unfiltered.adguard-dns.com/dns-query",     // AdGuard 无过滤版
"https://freedns.controld.com/p0",                  // Control D 无过滤版
"https://public.dns.iij.jp/dns-query",              // IIJ (日本)
"https://doh.dns.sb/dns-query",                     // DNS.SB
"https://jp.tiar.app/dns-query",                    // TIAR (日本)
"https://wikimedia-dns.org/dns-query",              // Wikimedia
"https://doh.ffmuc.net/dns-query",                  // Freifunk München
"https://sky.rethinkdns.com/dns-query",             // RethinkDNS
```

### 🛡️ 带过滤的 DNS

提供广告拦截、恶意网站过滤或内容审查功能：

```go
"https://dns.nextdns.io/dns-query",                           // NextDNS (可配置)
"https://doh.opendns.com/dns-query",                          // OpenDNS (安全过滤)
"https://dns.dnsguard.pub/dns-query",                         // DNS Guard (广告拦截)
"https://doh.cleanbrowsing.org/doh/security-filter/",         // CleanBrowsing (安全)
```

### 如何选择？

```go
// 场景 1：需要完全中立的 DNS 解析
// 仅保留纯净 DNS，注释掉过滤类服务器

// 场景 2：需要广告拦截
// 优先使用 DNS Guard 或 AdGuard

// 场景 3：企业/家庭安全过滤
// 使用 CleanBrowsing 或 NextDNS

// 场景 4：混合使用（当前默认）
// 保持所有服务器，随机负载均衡
```

## 架构

```
┌─────────┐    ┌──────────┐    ┌────────────┐
│ 客户端  │───▶│ DoH 服务器│───▶│ 缓存检查    │
└─────────┘    └──────────┘    └────────────┘
                                      │
                          ┌───────────┴────────────┐
                          ▼                        ▼
                    ┌─────────┐              ┌─────────┐
                    │ HIT     │              │ MISS    │
                    │ 直接返回 │              │ 查询上游 │
                    └─────────┘              └─────────┘
                                                   │
                                    ┌──────────────┼──────────────┐
                                    ▼              ▼              ▼
                              ┌─────────┐    ┌─────────┐    ┌─────────┐
                              │ 上游 1  │    │ 上游 2  │    │ 上游 3  │
                              └─────────┘    └─────────┘    └─────────┘
                                    │              │              │
                                    └──────────────┴──────────────┘
                                              │
                                         ▼ 首个成功响应
                                    ┌──────────────┐
                                    │ 写入缓存      │
                                    │ 返回客户端    │
                                    └──────────────┘
```

## 性能调优

### Cloud Run 推荐配置

```bash
# 个人使用（< 100 QPS）
gcloud run deploy doh-server \
  --memory 256Mi \
  --cpu 1 \
  --max-instances 5

# 小团队（100-1000 QPS）
gcloud run deploy doh-server \
  --memory 512Mi \
  --cpu 2 \
  --max-instances 20 \
  --min-instances 1

# 公共服务（> 1000 QPS）
gcloud run deploy doh-server \
  --memory 1Gi \
  --cpu 2 \
  --max-instances 100 \
  --min-instances 5
```

### 环境变量调优

```bash
# 追求速度（增加并发，牺牲上游负载）
BATCH_SIZE=5 TIMEOUT=2

# 节省成本（减少并发，增加缓存）
BATCH_SIZE=2 CACHE_TTL=1800

# 平衡模式（默认）
BATCH_SIZE=3 CACHE_TTL=600
```

## 已知限制

| 限制 | 影响 | 改进方案 |
|------|------|----------|
| 内存缓存，重启丢失 | 容器重启后首批请求慢 | 接入 Redis/Memcached |
| 无上游健康检查 | 可能查询失效节点 | 定期探测，动态移除 |
| 无地理位置优化 | 跨区域延迟高 | GeoIP 选择就近上游 |
| 无查询统计 | 无法监控异常 | 集成 Prometheus |
| 无速率限制 | 可能被滥用 | 基于 IP 限流 |

## 监控

```bash
# 查看日志
gcloud run services logs read doh-server --region asia-east1

# 实时日志
gcloud run services logs tail doh-server --region asia-east1

# 服务指标
gcloud run services describe doh-server --region asia-east1
```

## 许可证

MIT License

## 参考

- [RFC 8484: DNS Queries over HTTPS](https://datatracker.ietf.org/doc/html/rfc8484)
- [Google Cloud Run 文档](https://cloud.google.com/run/docs)
