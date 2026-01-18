package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/masallsome/mas-gpu-scheduler/pkg/webhook"
)

func main() {
	var port int
	var certFile, keyFile string

	// 1. 定义命令行参数
	flag.IntVar(&port, "port", 8443, "Webhook server port (default: 8443)")
	flag.StringVar(&certFile, "tls-cert-file", "/etc/webhook/certs/tls.crt", "File containing the default x509 Certificate for HTTPS")
	flag.StringVar(&keyFile, "tls-private-key-file", "/etc/webhook/certs/tls.key", "File containing the default x509 private key matching --tls-cert-file")
	flag.Parse()

	// 2. [核心] 加载 TLS 证书对
	// Webhook 必须通过 HTTPS 提供服务，所以必须加载公钥(crt)和私钥(key)。
	// 这些文件通常由 K8s Secret 挂载到 Pod 容器中。
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		log.Fatalf("Failed to load key pair: %v", err)
	}

	// 3. 配置 HTTPS 服务器
	whsvr := &webhook.WebhookServer{
		Server: &http.Server{
			Addr:      fmt.Sprintf(":%d", port),
			// 只有加载了证书，服务器才能进行 SSL/TLS 握手
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{pair}},
		},
	}

	// 4. [核心] 注册路由处理函数
	// 当 K8s API Server 发送请求到 "/mutate" 路径时，
	// 由 whsvr.Serve 方法处理（该方法在 pkg/webhook/mutate.go 中定义，负责具体的修改逻辑）
	mux := http.NewServeMux()
	mux.HandleFunc("/mutate", whsvr.Serve)
	whsvr.Server.Handler = mux

	log.Printf("Starting Webhook Server on port %d", port)
	
	// 5. 启动 HTTPS 服务
	// ListenAndServeTLS 会阻塞运行。注意前两个参数为空，因为我们已经在上面 TLSConfig 中手动提供了证书。
	if err := whsvr.Server.ListenAndServeTLS("", ""); err != nil {
		log.Fatalf("Failed to listen and serve webhook server: %v", err)
	}
}
