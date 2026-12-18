package bootstrap

import (
	"crypto/tls"
	"errors"
	"go.uber.org/zap"
	"net/http"
	"server/global"
	"time"
)

func InitServer() {
	server := &http.Server{
		Addr:    global.Config.Address,
		Handler: engine,
	}

	if !global.FLAG_TLS && (global.TLS_CERT != "" || global.TLS_KEY != "") {
		global.Logger.Warn("--tls 未启用，--tls-cert/--tls-key 将被忽略")
	}

	if global.FLAG_TLS {
		certFile, keyFile, err := resolveTLSCert()
		if err != nil {
			Release()
			global.Logger.Fatal("init tls cert fail", zap.Error(err))
		}
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			Release()
			global.Logger.Fatal("load tls cert fail", zap.Error(err))
		}
		server.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}
	}

	go func() {
		var err error
		if global.FLAG_TLS {
			err = server.ListenAndServeTLS("", "")
		} else {
			err = server.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			Release()
			global.Logger.Fatal("server listen fail", zap.Error(err))
		}
	}()
	time.Sleep(time.Second)
	releaseFunc = append(releaseFunc, func() {
		_ = server.Close()
	})
	if global.FLAG_TLS {
		global.Logger.Info("server listen on address: " + global.Config.Address + " (https)")
	} else {
		global.Logger.Info("server listen on address: " + global.Config.Address)
	}
}
