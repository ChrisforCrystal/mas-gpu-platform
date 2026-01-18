package deviceplugin

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/grpc"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"
)

// MockGPUPlugin implements the Kubernetes Device Plugin interface
type MockGPUPlugin struct {
    pluginapi.UnimplementedDevicePluginServer
	devs []*pluginapi.Device
	server *grpc.Server
	stop   chan interface{} // Signal to stop the server
}

// NewMockGPUPlugin initializes the plugin
func NewMockGPUPlugin(count int) *MockGPUPlugin {
	devs := make([]*pluginapi.Device, count)
	for i := 0; i < count; i++ {
		// Mock Topology:
		// GPUs 0-3 -> NUMA Node 0 (Socket 0)
		// GPUs 4-7 -> NUMA Node 1 (Socket 1)
		numaNode := int64(0)
		if i >= 4 {
			numaNode = 1
		}

		devs[i] = &pluginapi.Device{
			ID:     fmt.Sprintf("mock-gpu-%d", i),
			Health: pluginapi.Healthy, // Fixed: use Healthy instead of HealthHealthy
			Topology: &pluginapi.TopologyInfo{
				Nodes: []*pluginapi.NUMANode{
					{ID: numaNode},
				},
			},
		}
	}
	return &MockGPUPlugin{
		devs: devs,
		stop: make(chan interface{}),
	}
}

// Start API Server
func (m *MockGPUPlugin) Start() error {
	// Not implemented here, logic will be in Serve()
	return nil
}

// Stop API Server
func (m *MockGPUPlugin) Stop() error {
	if m.server != nil {
		m.server.Stop()
	}
	close(m.stop)
	return nil
}

// GetDevicePluginOptions returns options to be communicated with Device Manager
func (m *MockGPUPlugin) GetDevicePluginOptions(context.Context, *pluginapi.Empty) (*pluginapi.DevicePluginOptions, error) {
	return &pluginapi.DevicePluginOptions{
		PreStartRequired: false,
	}, nil
}

// ListAndWatch returns a stream of List of Devices
// Whenever a device state changes or a device disappears, ListAndWatch returns the new list
// ListAndWatch 是设备插件的核心方法。它建立了一个长连接 (Stream)，用于向 Kubelet 汇报设备状态。
// 当设备状态发生变化（如设备损坏、新增设备）时，插件需要通过这个 Stream 推送最新的设备列表。
func (m *MockGPUPlugin) ListAndWatch(e *pluginapi.Empty, s pluginapi.DevicePlugin_ListAndWatchServer) error {
	log.Println("ListAndWatch started (ListAndWatch 已启动)")
	// Send initial list
	// 1. 发送初始设备列表。这是必须的，否则 Kubelet 不知道有哪些设备可用。
	if err := s.Send(&pluginapi.ListAndWatchResponse{Devices: m.devs}); err != nil {
		return err
	}

	// Keep stream open. In a real plugin, we would watch for hardware events.
	// Here we just block until stop.
	// 2. 保持连接开启。
	// 在真实的硬件插件中，这里通常会有一个 select 循环来监听硬件事件（如 udev 事件）。
	// 一旦检测到硬件变动，就再次调用 s.Send() 推送新列表。
	// 但因为我们的设备是 Mock 的（模拟的），状态不会变，所以直接阻塞直到插件停止。
	<-m.stop
	return nil
}

// Implement mustEmbedUnimplementedDevicePluginServer
func (m *MockGPUPlugin) mustEmbedUnimplementedDevicePluginServer() {}

// Allocate is called during container creation when a user requests the resource
// Allocate 在 Kubelet要把容器跑起来之前调用。
// 它的入参包含了调度器分配给该容器的设备 ID 列表。
// 它的出参用于告诉 Kubelet：如何配置容器环境才能让它访问到这些设备（如设置环境变量、挂载设备文件等）。
func (m *MockGPUPlugin) Allocate(ctx context.Context, req *pluginapi.AllocateRequest) (*pluginapi.AllocateResponse, error) {
	log.Println("Allocate called (Allocate 被调用)")
	responses := pluginapi.AllocateResponse{}

	// Kubelet 可能会一次性为同一个 Pod 里的多个容器申请设备，所以这里遍历请求
	for _, containerReq := range req.ContainerRequests {
		log.Printf("Allocating devices: %v", containerReq.DevicesIDs)
		
		// Calculate NUMA Node for the first allocated device
		// instead of parsing the ID string, we look it up in our stored device list.
		// 这样更严谨：直接读取我们在 NewMockGPUPlugin 里定义的拓扑信息，而不是硬编码 ID 规则。
		allocatedNuma := "0" // Default fallback
		if len(containerReq.DevicesIDs) > 0 {
			firstID := containerReq.DevicesIDs[0]
			for _, dev := range m.devs {
				if dev.ID == firstID {
					if dev.Topology != nil && len(dev.Topology.Nodes) > 0 {
						allocatedNuma = fmt.Sprintf("%d", dev.Topology.Nodes[0].ID)
					}
					break
				}
			}
		}

		// Mock logic: return the device IDs as env vars
		// 模拟逻辑：我们不挂载真实的 /dev/nvidiaX 设备文件，
		// 而是把分配到的设备 ID 写到环境变量里，供容器内部读取以验证分配结果。
		response := pluginapi.ContainerAllocateResponse{
			Envs: map[string]string{
				// 告诉容器它拿到了哪些“模拟 GPU”
                "MOCK_GPU_IDS": fmt.Sprintf("%v", containerReq.DevicesIDs), 
				
				// [新增] 模拟 NUMA 亲和性信息
				// 将来容器内的训练进程(PyTorch)可以读取这个变量，通过 taskset/numactl 绑定 CPU
				"MOCK_NUMA_NODE": allocatedNuma,

				// 安全措施：设置 NVIDIA_VISIBLE_DEVICES=none
				// 这样即使宿主机上真有 NVIDIA 卡，容器也看不到，防止测试污染真实环境。
                "NVIDIA_VISIBLE_DEVICES": "none", 
            },
		}
		responses.ContainerResponses = append(responses.ContainerResponses, &response)
	}
	return &responses, nil
}

// PreStartContainer is called, if indicated by Device Plugin Options, before each container start
func (m *MockGPUPlugin) PreStartContainer(context.Context, *pluginapi.PreStartContainerRequest) (*pluginapi.PreStartContainerResponse, error) {
	return &pluginapi.PreStartContainerResponse{}, nil
}

// GetPreferredAllocation (v1beta1)
func (m *MockGPUPlugin) GetPreferredAllocation(context.Context, *pluginapi.PreferredAllocationRequest) (*pluginapi.PreferredAllocationResponse, error) {
	return &pluginapi.PreferredAllocationResponse{}, nil
}

// Serve starts the gRPC server
func (m *MockGPUPlugin) Serve(socket string) error {
	m.server = grpc.NewServer([]grpc.ServerOption{}...)
	pluginapi.RegisterDevicePluginServer(m.server, m)

	// Remove existing socket if exists
	// net.Listen("unix", socket) ...
	// Implementation will be handled in main.go or utility
	return nil
}
