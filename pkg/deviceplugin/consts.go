package deviceplugin

const (
	// ResourceName is the name of the resource exposed to K8s
	ResourceName = "mas.com/mock-gpu"
	// DeviceSocket is the socket path for our plugin
	DeviceSocket = "mock-gpu.sock"
	// KubeletSocket is the kubelet device plugin socket
	KubeletSocket = "kubelet.sock"
)
