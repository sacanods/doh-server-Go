# DNS-over-HTTPS Server Go

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)

English | [简体中文](README.zh.md)

A lightweight DNS-over-HTTPS (DoH) proxy server with multi-upstream failover and intelligent caching.

## Features

- **Multi-Upstream Support**: Built-in 15 public DoH providers
- **Intelligent Routing**: Random load balancing + concurrent queries
- **Automatic Failover**: Seamlessly switches to healthy upstreams
- **Memory Caching**: Reduces latency for repeated queries
- **RFC 8484 Compliant**: Standard DoH protocol support
- **Cloud Native**: One-click deployment to GCP Cloud Run/App Engine

## Quick Start

### Local Development

```bash
# Clone repository
git clone https://github.com/your-username/doh-server-go.git
cd doh-server-go

# Run server
go run main.go

# Test
curl "http://localhost:8080/dns-query?dns=AAABAAABAAAAAAAAA3d3dwdleGFtcGxlA2NvbQAAAQAB"
```

### Docker Deployment

```bash
# Build and run
docker build -t doh-server .
docker run -p 8080:8080 -e CACHE_TTL=300 doh-server
```

### Google Cloud Deployment

```bash
# Cloud Run (Recommended)
./deploy.sh  # Select option 1

# App Engine
./deploy.sh  # Select option 2
```

## Configuration

Configure via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Listen port |
| `CACHE_TTL` | `600` | Cache TTL (seconds) |
| `BATCH_SIZE` | `3` | Concurrent upstream count |
| `TIMEOUT` | `4` | Upstream timeout (seconds) |

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/dns-query` | GET/POST | DoH query endpoint |
| `/health` | GET | Health check |
| `/` | GET | Service information |

## Upstream DNS Server Classification

The built-in upstream DNS servers are divided into two categories. **Please choose according to your needs**:

### Unfiltered DNS (Pure Resolution)
These servers provide raw DNS resolution without content filtering or hijacking:

- `1.0.0.1` - Cloudflare DNS
- `8.8.4.4` - Google Public DNS
- `208.67.220.220` - OpenDNS
- `unfiltered.adguard-dns.com` - AdGuard 
- `freedns.controld.com/p0` - Control D 
- `public.dns.iij.jp` - IIJ Public DNS
- `doh.dns.sb` - DNS.SB
- `jp.tiar.app` - TIAR App
- `wikimedia-dns.org` - Wikimedia DNS
- `doh.ffmuc.net` - Freifunk München
- `sky.rethinkdns.com` - RethinkDNS

### Filtered DNS (With Content Blocking)
These servers provide additional security filtering or content blocking features:

- `dns.nextdns.io` - NextDNS (configurable filtering rules)
- `doh.opendns.com` - OpenDNS (may block malicious sites)
- `dns.dnsguard.pub` - DNS Guard (ad blocking)
- `doh.cleanbrowsing.org/doh/security-filter/` - CleanBrowsing (security filter)

**Recommendations**:
- For completely neutral DNS resolution, comment out filtered servers in `main.go`
- For ad blocking or parental control, prioritize filtered servers
- Adjust the upstream list based on your network environment and latency tests

## Architecture

### Core Flow

```
Client Request → Cache Check → Upstream Query (Concurrent) → Response Validation → Return Result
                    ↓ HIT                  ↓ MISS
                 Return Directly        Write to Cache
```

### Query Strategy

1. **Random Shuffle**: Randomly order upstream servers for each request
2. **Batch Concurrency**: Query N upstreams simultaneously (default: 3)
3. **Fast Response**: Return immediately upon first successful response
4. **Automatic Failover**: Move to next batch if all current queries fail
5. **RCODE Validation**: Only cache responses with RCODE=0 (no error)

### Caching Mechanism

- **Key Format**: `doh_<md5(method:query:body)>`
- **TTL**: Configurable (default: 10 minutes)
- **Auto Cleanup**: Purge expired entries every minute
- **Thread-Safe**: Protected by `sync.RWMutex`

## Performance Optimization

### Cloud Run Configuration

```bash
# Low traffic (< 10 QPS)
--memory 256Mi --cpu 1 --max-instances 3

# Medium traffic (10-100 QPS)
--memory 512Mi --cpu 2 --max-instances 10

# High traffic (> 100 QPS)
--memory 1Gi --cpu 2 --max-instances 50 --min-instances 2
```

### Parameter Tuning

```bash
# Faster response (increase concurrency)
BATCH_SIZE=5

# Cost savings (reduce concurrency)
BATCH_SIZE=2

# Long cache (reduce upstream requests)
CACHE_TTL=1800

# Short cache (more timely DNS updates)
CACHE_TTL=60
```

## Monitoring and Logs

```bash
# Cloud Run logs
gcloud run services logs read doh-server --region asia-east1 --limit 50

# Live logs
gcloud run services logs tail doh-server --region asia-east1

# Service metrics
gcloud run services describe doh-server --region asia-east1
```

## Known Limitations

### 1. Cache Persistence
- **Issue**: Uses in-memory cache, lost on container restart
- **Impact**: Higher latency for initial requests after restart
- **Future**: Integrate Redis/Memcached for persistence

### 2. Upstream Health Checks
- **Issue**: No active health monitoring of upstream servers
- **Impact**: May query failed upstream servers
- **Future**: Periodic probing and dynamic removal of failed nodes

### 3. Geographic Optimization
- **Issue**: Does not select nearest upstream based on client location
- **Impact**: Cross-region queries may increase latency
- **Future**: GeoIP-based upstream selection

### 4. DNS Query Statistics
- **Issue**: Lacks query logging and analytics
- **Impact**: Cannot monitor popular domains or anomalies
- **Future**: Integrate Prometheus/Google Cloud Monitoring

### 5. Rate Limiting
- **Issue**: No client rate limiting implemented
- **Impact**: Potential abuse leading to cost increase
- **Future**: IP-based QPS throttling

## Contributing

Issues and Pull Requests are welcome!

1. Fork this repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

## License

MIT License - see [LICENSE](LICENSE) file for details

## Resources

- [RFC 8484 - DNS Queries over HTTPS](https://datatracker.ietf.org/doc/html/rfc8484)
- [Google Cloud Run Documentation](https://cloud.google.com/run/docs)
- [Public DoH Servers List](https://github.com/curl/curl/wiki/DNS-over-HTTPS)
