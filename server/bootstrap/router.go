package bootstrap

import (
	"github.com/gin-gonic/gin"
	"os"
	"server/global"
	"strings"
)

var engine *gin.Engine

var Route func(e *gin.Engine)

func InitRouter() {
	if global.MODE == "prod" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	engine = gin.Default()

	// 默认不信任任何代理头，防止伪造 X-Forwarded-For 绕过按 IP 的登录安全策略与限流；
	// 部署在反向代理之后时，可通过环境变量 GOSTC_TRUSTED_PROXIES 指定可信代理由逗号分隔的 IP/网段
	if v := strings.TrimSpace(os.Getenv("GOSTC_TRUSTED_PROXIES")); v != "" {
		var proxies []string
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				proxies = append(proxies, p)
			}
		}
		if err := engine.SetTrustedProxies(proxies); err != nil {
			global.Logger.Warn("set trusted proxies fail, fallback to none: " + err.Error())
			_ = engine.SetTrustedProxies(nil)
		}
	} else {
		_ = engine.SetTrustedProxies(nil)
	}

	if Route != nil {
		Route(engine)
	}
	global.Logger.Info("init router finish")
}
