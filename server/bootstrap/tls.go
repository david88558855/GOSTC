package bootstrap

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"server/global"
	"time"
)

const (
	tlsCertFile = "server.crt"
	tlsKeyFile  = "server.key"
)

// resolveTLSCert 返回本次 HTTPS 使用的证书与私钥路径。
// 显式指定了 --tls-cert/--tls-key 时使用指定证书；
// 否则使用 data/tls 下的自签证书（不存在则自动生成）。
func resolveTLSCert() (string, string, error) {
	if global.TLS_CERT != "" || global.TLS_KEY != "" {
		if global.TLS_CERT == "" || global.TLS_KEY == "" {
			return "", "", fmt.Errorf("--tls-cert 与 --tls-key 必须成对提供")
		}
		certFile := resolveTLSPath(global.TLS_CERT)
		keyFile := resolveTLSPath(global.TLS_KEY)
		if _, err := tls.LoadX509KeyPair(certFile, keyFile); err != nil {
			return "", "", fmt.Errorf("加载 TLS 证书失败 (cert=%s key=%s): %w", certFile, keyFile, err)
		}
		return certFile, keyFile, nil
	}
	return ensureSelfSignedCert()
}

// resolveTLSPath 绝对路径原样使用，相对路径按应用目录 BASE_PATH 解析
func resolveTLSPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(global.BASE_PATH, p)
}

// ensureSelfSignedCert 确保 data/tls 下存在可用的自签证书，存在则复用，否则生成
func ensureSelfSignedCert() (string, string, error) {
	dir := filepath.Join(global.BASE_PATH, "data", "tls")
	certFile := filepath.Join(dir, tlsCertFile)
	keyFile := filepath.Join(dir, tlsKeyFile)

	if _, err := tls.LoadX509KeyPair(certFile, keyFile); err == nil {
		return certFile, keyFile, nil
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", "", fmt.Errorf("创建 TLS 目录失败: %w", err)
	}

	certPEM, keyPEM, err := generateSelfSignedCert()
	if err != nil {
		return "", "", err
	}
	if err := os.WriteFile(certFile, certPEM, 0644); err != nil {
		return "", "", fmt.Errorf("写入 TLS 证书失败: %w", err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0600); err != nil {
		return "", "", fmt.Errorf("写入 TLS 私钥失败: %w", err)
	}
	if err := os.Chmod(keyFile, 0600); err != nil {
		return "", "", fmt.Errorf("设置 TLS 私钥权限失败: %w", err)
	}
	return certFile, keyFile, nil
}

// generateSelfSignedCert 生成自签证书（ECDSA P-256，有效期 10 年）
func generateSelfSignedCert() ([]byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("生成 TLS 私钥失败: %w", err)
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, fmt.Errorf("生成 TLS 证书序列号失败: %w", err)
	}
	serial.Add(serial, big.NewInt(1)) // 保证序列号为正数

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "gostc-self-signed", Organization: []string{"gostc"}},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	if hostname, err := os.Hostname(); err == nil && hostname != "" {
		tmpl.DNSNames = append(tmpl.DNSNames, hostname)
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
				continue
			}
			tmpl.IPAddresses = append(tmpl.IPAddresses, ipNet.IP)
		}
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, fmt.Errorf("生成 TLS 证书失败: %w", err)
	}
	keyBytes, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, fmt.Errorf("编码 TLS 私钥失败: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})
	return certPEM, keyPEM, nil
}
