# MAS GPU Scheduler (Hardcore Mode)

We have pivoted from a configuration-based project to a full-blown **Cloud Native Development** project.

## Components Implemented (Go)

### 1. Mock GPU Device Plugin (`cmd/mock-device-plugin`)

- **What it does**: Tricks the Kubelet into thinking the node has 8 NVIDIA GPUs (`mas.com/mock-gpu`).
- **Tech**: gRPC, K8s Device Plugin API.
- **Status**: ✅ Builds & Runs.

### 2. Virtual GPU Operator (Webhook) (`cmd/webhook`)

- **What it does**: Intercepts Pod creation. If a Pod asks for Mock GPU, it injects a Sidecar that consumes real RAM (256MB per GPU).
- **Tech**: Mutating Admission Webhook, JSON Patch.
- **Status**: ✅ Builds & Runs.

### 3. Custom Bin-packing Scheduler (`cmd/scheduler`)

- **What it does**: A custom K8s Scheduler that scores nodes based on "Bin Packing" (fill one node before using another).
- **Tech**: K8s Scheduler Framework, Score Plugin.
- **Status**: ⚠️ Code Complete (Build requires careful dependency alignment).

## Production Insights: The "Real" Allocate (生产环境揭秘)

While our Mock Plugin allocates by setting environment variables, here is what happens in a **Real (NVIDIA/Hami)** production environment during `Allocate`:

1.  **Device Binding (挂载设备文件)**:
    - The plugin tells Kubelet (via CRI) to bind-mount host devices like `/dev/nvidia0`, `/dev/nvidiactl` into the container.
    - Without this, `nvidia-smi` inside the container would fail with "No device found".

2.  **Driver Injection (挂载驱动库)**:
    - The plugin mounts host driver libraries (e.g., `/usr/lib/libcuda.so`, `libnvidia-ml.so`) into the container.
    - This ensures the container matches the host kernel driver version, preventing "Version Mismatch" errors.

3.  **API Hijacking (vGPU only)**:
    - Advanced plugins (like **Hami**) inject `LD_PRELOAD=/usr/lib/libvcuda.so`.
    - This library intercepts CUDA calls (like `cuMemAlloc`) to enforce memory limits (e.g., slicing 4GB out of 80GB), implementing true hardware isolation.

4.  **API Hijacking (vGPU only)**:
    - Advanced plugins (like **Hami**) inject `LD_PRELOAD=/usr/lib/libvcuda.so`.
    - This library intercepts CUDA calls (like `cuMemAlloc`) to enforce memory limits (e.g., slicing 4GB out of 80GB), implementing true hardware isolation.

## The Scheduling Pipeline: Filter First, Score Later (调度流水线)

To implement advanced logic like "Bin Packing" or "Topology Awareness", the Scheduler follows a strict pipeline:

1.  **Filter Phase (Pass/Fail) - "Can it fit?"**
    - **Concept**: Hard Constraints (硬指标).
    - **Action**: The scheduler checks every node. If a node doesn't meet requirements (e.g., mismatched NUMA, insufficient GPU count), it returns `Unschedulable`.
    - **Result**: A list of "Feasible Nodes".

2.  **Score Phase (0-100) - "Is it the best?"**
    - **Concept**: Soft Constraints (优选指标).
    - **Action**: The scheduler ranks the "Feasible Nodes". For example, Bin Packing gives higher scores to nodes that are already partially filled, to save empty nodes for large jobs.
    - **Result**: The Node with the highest score wins the Pod.

## How to Run (Kind Cluster)

### Prerequisites

- Docker
- Kind
- Go 1.23+

### 1. Setup

```bash
# Create Kind cluster if not exists
kind create cluster
```

### 2. Deploy Mock GPU Plugin

```bash
make build-plugin
make load-kind
make deploy-plugin
```

_Verify_: `kubectl get nodes -o yaml | grep mas.com/mock-gpu` should show capacity: 8.

### 3. Deploy Virtual GPU Webhook

```bash
make build-webhook
make load-kind
make deploy-webhook
```

### 4. Deploy Custom Scheduler

```bash
make build-scheduler
make load-kind
make deploy-scheduler
```

### 5. Run End-to-End Test

```bash
make test-full-stack
```

This deploys a Pod requesting `mas.com/mock-gpu: 2`.

- The Webhook will inject a sidecar eating 512MB RAM.
- The Device Plugin will allocate 2 virtual GPUs.
- The Scheduler will try to pack it.

## Debugging

- Plugin Logs: `kubectl logs -n kube-system -l name=mock-gpu-device-plugin`
- Webhook Logs: `kubectl logs -n kube-system -l app=mas-webhook`
