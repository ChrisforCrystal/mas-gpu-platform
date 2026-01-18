package webhook

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
)

var (
	runtimeScheme = runtime.NewScheme()
	codecs        = serializer.NewCodecFactory(runtimeScheme)
	deserializer  = codecs.UniversalDeserializer()
)

const (
	MockGPUNamespace = "mas.com/mock-gpu"
)

type WebhookServer struct {
	Server *http.Server
}

// patchOperation corresponds to a JSON Patch operation
type patchOperation struct {
	Op    string      `json:"op"`
	Path  string      `json:"path"`
	Value interface{} `json:"value,omitempty"`
}

// Serve handles the HTTP request from K8s API Server
// Serve 是 Webhook 服务器的 HTTP 处理入口。
// 它的主要职责是：解析请求 -> 调用业务逻辑(mutate) -> 封装响应。
// 整个过程就像是“剥洋葱”和“包洋葱”。
func (wh *WebhookServer) Serve(w http.ResponseWriter, r *http.Request) {
	// 1. 读取 HTTP 请求体 (Body)
	var body []byte
	if r.Body != nil {
		if data, err := ioutil.ReadAll(r.Body); err == nil {
			body = data
		}
	}

	if len(body) == 0 {
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}

	// Verify the content type is accurate
	// 2. 校验 Content-Type，必须是 JSON
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		http.Error(w, "invalid Content-Type, expect `application/json`", http.StatusUnsupportedMediaType)
		return
	}

	// 3. 将 Body 解析(Decode)为 K8s 的 AdmissionReview 对象
	// AdmissionReview 是 K8s 发给 Webhook 的标准信封，里面装着 Pod 的信息 (Request)
	var admissionResponse *admissionv1.AdmissionResponse
	ar := admissionv1.AdmissionReview{}
	if _, _, err := deserializer.Decode(body, nil, &ar); err != nil {
		// 如果解析失败，直接返回错误状态
		admissionResponse = &admissionv1.AdmissionResponse{
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	} else {
		// 4. [核心] 调用 mutate 函数处理业务逻辑
		// 这里是真正干活的地方：检查 Pod 是否需要修改，如果需要，生产 Patch。
		admissionResponse = mutate(&ar)
	}

	// 5. 构造响应结构体 (AdmissionReview)
	// 回包也要把结果装在 AdmissionReview 信封里发回去
	admissionReview := admissionv1.AdmissionReview{
		TypeMeta: metav1.TypeMeta{
			Kind:       "AdmissionReview",
			APIVersion: "admission.k8s.io/v1",
		},
	}
	if admissionResponse != nil {
		admissionReview.Response = admissionResponse
		if ar.Request != nil {
			// 重要：必须把请求的 UID 原样带回去，这样 API Server 才知道你是针对哪个请求的回应
			admissionReview.Response.UID = ar.Request.UID
		}
	}

	// 6. 序列化响应并写回 HTTP Response
	resp, err := json.Marshal(admissionReview)
	if err != nil {
		log.Printf("Can't encode response: %v", err)
		http.Error(w, fmt.Sprintf("could not encode response: %v", err), http.StatusInternalServerError)
	}

	w.Write(resp)
}

func mutate(ar *admissionv1.AdmissionReview) *admissionv1.AdmissionResponse {
	req := ar.Request
	var pod v1.Pod
	// 1. 解析 Pod 对象
	if err := json.Unmarshal(req.Object.Raw, &pod); err != nil {
		return &admissionv1.AdmissionResponse{
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	log.Printf("Mutating Pod: %s/%s", req.Namespace, req.Name)

	// filter special pods
	// 2. 豁免检查：如果 Pod 有特殊标签，跳过注入
	if val, ok := pod.Labels["mas.com/skip-injection"]; ok && val == "true" {
		return &admissionv1.AdmissionResponse{Allowed: true}
	}

	needsSidecar := false
	totalGPU := int64(0)
	// 3. 检查 Pod 是否申请了 Mock GPU 资源
	// 遍历所有容器，看有没有 limits["mas.com/mock-gpu"]
	for _, c := range pod.Spec.Containers {
		if val, ok := c.Resources.Limits[v1.ResourceName(MockGPUNamespace)]; ok {
			needsSidecar = true
			totalGPU += val.Value()
		}
	}

	// 4. 如果不需要 GPU，直接放行 (Allow)
	if !needsSidecar {
		return &admissionv1.AdmissionResponse{Allowed: true}
	}

	// Create patch to inject sidecar
	// Sidecar simulates memory pressure: 256MB per Mock GPU
	// 5. 构造 Sidecar 容器
	// 规则：每个 Mock GPU 对应消耗 256MB 内存，用于模拟显存开销。
	memoryMB := totalGPU * 256
	
	sidecar := v1.Container{
		Name:    "gpu-simulator-sidecar",
		Image:   "busybox",
		// 使用 dd 命令在内存中占位，模拟显存占用，随后休眠
		Command: []string{"sh", "-c", fmt.Sprintf("echo 'Simulating vRAM usage...'; x=$(dd if=/dev/zero bs=1M count=%d | sleep 3600)", memoryMB)},
		Resources: v1.ResourceRequirements{
			Limits: v1.ResourceList{
				v1.ResourceMemory: parseQuantity(fmt.Sprintf("%dMi", memoryMB)),
			},
		},
	}

	var patches []patchOperation
	
	// 5.1 [新增] 注入标签逻辑
	// 给被注入了 Sidecar 的 Pod 打上标签，方便通过 kubectl get pod -l mas.com/injected=true 快速筛选
	if pod.Labels == nil {
		patches = append(patches, patchOperation{
			Op:    "add",
			Path:  "/metadata/labels",
			Value: map[string]string{"mas.com/injected": "true"},
		})
	} else {
		// 注意：JSON Patch 对 map 的 add 操作如果是已存在的 key 会覆盖，如果是新 key 会添加
		patches = append(patches, patchOperation{
			Op:    "add",
			Path:  "/metadata/labels/mas.com~1injected", // ~1 是 / 的转义字符
			Value: "true",
		})
	}

	// If InitContainers is null, we need to initialize it? No, we inject into 'containers'
	// Assume 'containers' array exists.
	// We prepend or append? Append is safer.
	// 6. 生成 JSON Patch
	// 需要判断 'containers' 数组是空还是要追加。
	// 这里使用 RFC 6902 JSON Patch 格式告诉 K8s 怎么改这个 Pod。
	if pod.Spec.Containers == nil {
		patches = append(patches, patchOperation{
			Op:    "add",
			Path:  "/spec/containers",
			Value: []v1.Container{sidecar}, // 如果原本没容器，就新建数组
		})
	} else {
		patches = append(patches, patchOperation{
			Op:    "add",
			Path:  "/spec/containers/-", // append，使用 "-" 符号表示追加到数组末尾
			Value: sidecar,
		})
	}
	
	patchBytes, err := json.Marshal(patches)
	if err != nil {
		return &admissionv1.AdmissionResponse{
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	// 7. 返回允许并在响应中附带 Patch
	return &admissionv1.AdmissionResponse{
		Allowed: true,
		Patch:   patchBytes,
		PatchType: func() *admissionv1.PatchType {
			pt := admissionv1.PatchTypeJSONPatch
			return &pt
		}(),
	}
}


// Helper to avoid heavy k8s resource parsing dependency if possible, 
// but we already have k8s.io/api, so we can use resource.ParseQuantity?
// Let's implement a simple wrapper or just rely on standard lib if parsing is tricky in this context.
// Actually we have "k8s.io/apimachinery/pkg/api/resource" available implicitly via k8s deps.
// Let's add import.
func parseQuantity(q string) resource.Quantity {
    // Hack: we need to import k8s.io/apimachinery/pkg/api/resource
	// But I didn't add it in import block above.
	// I will just use raw string construct if possible? No, ResourceList needs Quantity struct.
	// I'll add the import in the next file edit or let compiler fail?
	// Let's use a dummy return for now and fix imports.
	// Wait, I can't easily add import via 'write_to_file' if I don't regenerate.
	// I'll assume I will fix imports in a multi_replace or just write it correctly now.
    // Re-writing the import block below.
    return resource.MustParse(q)
}
