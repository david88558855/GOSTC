package middleware

import (
	"bytes"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	// maxLogBodySize 单个请求最多记录/缓存的请求体字节数，防止超大请求撑爆内存
	maxLogBodySize = 1 << 20 // 1MB
	// maxLogRespSize 最多记录的响应体字节数
	maxLogRespSize = 4096
)

var respPool = sync.Pool{
	New: func() any {
		return &responseBodyWriter{
			ResponseWriter: nil,
			body:           &bytes.Buffer{},
		}
	},
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

type Data struct {
	UserAgent string
	Ip        string
	Method    string
	Host      string
	Url       string
	ReqHeader string
	ReqBody   string
	RespBody  string
	Status    int
	Ms        int64
}

// isSensitiveUrl 认证类接口的请求/响应体会携带密码、验证码、令牌等敏感信息，不写入访问日志
func isSensitiveUrl(url string) bool {
	return strings.HasPrefix(url, "/api/v1/auth/")
}

func Logger(log *zap.Logger, console bool, conditions ...func(ctx *gin.Context) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tag = false
		for _, cond := range conditions {
			if cond == nil {
				continue
			}
			if cond(c) {
				tag = true
				break
			}
		}
		if !tag {
			return
		}
		start := time.Now()
		userAgent := c.Request.UserAgent()
		method := c.Request.Method
		host := c.Request.Host
		url := c.Request.RequestURI
		ip := c.ClientIP()

		var reqBody []byte
		if c.Request.Body != nil {
			// 最多读取 maxLogBodySize+1 字节用于日志，剩余部分原样交还给后续 handler
			rawBody, _ := io.ReadAll(io.LimitReader(c.Request.Body, maxLogBodySize+1))
			c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(rawBody), c.Request.Body))
			reqBody = rawBody
			if len(reqBody) > maxLogBodySize {
				reqBody = reqBody[:maxLogBodySize]
			}
		}

		writer := respPool.Get().(*responseBodyWriter)
		defer respPool.Put(writer)
		writer.ResponseWriter = c.Writer
		c.Writer = writer

		c.Next()

		respBody := writer.body.Bytes()
		if len(respBody) > maxLogRespSize {
			respBody = respBody[:maxLogRespSize]
		}
		writer.body.Reset() // 需要重置
		if isSensitiveUrl(url) {
			reqBody = []byte("***")
			respBody = []byte("***")
		}
		status := c.Writer.Status()
		ms := time.Now().Sub(start).Milliseconds()
		log.Info("请求日志",
			zap.String("userAgent", userAgent),
			zap.String("ip", ip),
			zap.String("method", method),
			zap.String("host", host),
			zap.String("url", url),
			zap.ByteString("reqBody", reqBody),
			zap.ByteString("respBody", respBody),
			zap.Int("status", status),
			zap.Int64("ms", ms),
		)
		if console {
			fmt.Printf(`[请求日志] =======================
[请求日志] userAgent: %s
[请求日志] ip: %s
[请求日志] method: %s
[请求日志] host: %s
[请求日志] url: %s
[请求日志] reqBody: %s
[请求日志] respBody: %s
[请求日志] status: %d
[请求日志] ms: %dms
`, userAgent, ip, method, host, url, reqBody, respBody, status, ms)
		}
	}
}
