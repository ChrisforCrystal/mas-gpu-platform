package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"

	"github.com/masallsome/mas-gpu-scheduler/pkg/deviceplugin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"
)

const (
	DevicePluginPath = pluginapi.DevicePluginPath // /var/lib/kubelet/device-plugins/
	SocketName       = "mock-gpu.sock"
)

func main() {
	log.Println("Starting Mock GPU Device Plugin... (启动模拟 GPU 设备插件...)")

	// 1. Initialize Plugin with 8 Mock GPUs
	// 1. 初始化插件，模拟 8 个 GPU 设备
	plugin := deviceplugin.NewMockGPUPlugin(8)

	// 2. Start gRPC Server
	// 2. 启动 gRPC 服务，监听 Unix Domain Socket
	serverSock := path.Join(DevicePluginPath, SocketName)
	if err := serve(plugin, serverSock); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	defer plugin.Stop()

	// 3. Register with Kubelet
	// 3. 向 Kubelet 注册该插件，告知我们的 Socket 地址和资源名称
	if err := register(); err != nil {
		log.Fatalf("Failed to register with Kubelet: %v", err)
	}
	log.Println("Registered with Kubelet (已向 Kubelet 注册)")

	// 4. Wait for Signal
	// 4. 阻塞等待系统中断信号 (如 Ctrl+C 或 SIGTERM)，以优雅退出
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutting down... (正在关闭...)")
}

// serve starts the gRPC server for the device plugin
// serve 函数用于启动设备插件的 gRPC 服务器
func serve(plugin *deviceplugin.MockGPUPlugin, socket string) error {
	// 清理可能存在的旧 Socket 文件
	os.Remove(socket)

	// 监听 Unix Socket
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}

	// 创建 gRPC 服务器并注册 DevicePlugin 服务
	server := grpc.NewServer()
	pluginapi.RegisterDevicePluginServer(server, plugin)

	// 在后台协程中运行服务器
	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatalf("gRPC server crashed: %v", err)
		}
	}()

	// Wait for server to start
	// 简单等待一秒，确保服务器已启动准备好接收请求
	time.Sleep(1 * time.Second)
	return nil
}

// register invokes the Kubelet's Registration gRPC service
// register 函数调用 Kubelet 的注册接口，将当前插件注册到 Kubelet
func register() error {
	// Kubelet 的默认 Socket 路径
	kubeletSock := path.Join(DevicePluginPath, "kubelet.sock")
	// 建立到 Kubelet 的 gRPC 连接
	conn, err := grpc.Dial(
		"unix://"+kubeletSock,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return err
	}
	defer conn.Close()

	// 创建注册客户端
	client := pluginapi.NewRegistrationClient(conn)
	// 构造注册请求
	req := &pluginapi.RegisterRequest{
		Version:      pluginapi.Version,          // 插件 API 版本
		Endpoint:     SocketName,                 // 我们的 Socket 文件名 (Kubelet 会反向连接这个 Socket)
		ResourceName: deviceplugin.ResourceName,  // 注册的资源名称 (如 mas.com/mock-gpu)
	}

	// 发起注册请求
	_, err = client.Register(context.Background(), req)
	return err
}
