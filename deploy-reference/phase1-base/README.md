# Phase 1: Base Deployment (基础部署)

This phase installs the core scheduling and virtualization components required for the MAS GPU Scheduler.
本阶段旨在部署 MAS GPU 调度器所需的核心调度与虚拟化组件。

## Components (核心组件)

### 1. Volcano (The Scheduler / 调度器)

Provides advanced batch scheduling capabilities:
提供高级批处理调度能力：

- **Gang Scheduling**: Ensures all-or-nothing scheduling for distributed training.
  **Gang Scheduling**: 确保分布式训练任务“全有或全无”调度，避免资源死锁。
- **Queue Management**: Fair-share and priority-based queues.
  **队列管理**: 支持多租户的公平共享（Fair-share）与优先级队列。

### 2. Hami (Virtualization Middleware / 虚拟化中间件)

Provides GPU virtualization and management:
提供 GPU 虚拟化与管理能力：

- **vGPU**: Hard/Soft isolation for sharing GPUs.
  **vGPU**: 支持 GPU 的硬/软隔离与共享。
- **Topology Awareness**: Optimizes placement based on NVLink/PCIe topology.
  **拓扑感知**: 基于 NVLink/PCIe 拓扑结构优化任务部署位置。

## Installation (安装步骤)

### Prerequisites (前置条件)

- Kubernetes Cluster (v1.20+)
- Helm 3+
- Nvidia Drivers & Runtime (for Hami/GPU features / 仅 GPU 场景需要)

### Quick Start (快速开始)

1. **Install Volcano (安装 Volcano)**

   ```bash
   ./install_volcano.sh
   ```

2. **Install Hami (安装 Hami)**

   ```bash
   ./install_hami.sh
   ```

## Verification: Gang Scheduling (验证：Gang Scheduling)

We have provided a sample `Volcano Job` that demonstrates Gang Scheduling. It requests 2 replicas and sets `minAvailable: 2`. This means the job will only start if the cluster can satisfy _both_ pods simultaneously.
我们提供了一个示例 `Volcano Job` 来演示 Gang Scheduling。该任务申请 2 个副本并设置 `minAvailable: 2`。这意味着只有当集群能同时满足 _两个_ Pod 的资源时，任务才会启动。

1. **Deploy the Job (部署任务)**

   ```bash
   kubectl apply -f examples/gang-job.yaml
   ```

2. **Check Status (查看状态)**

   ```bash
   # Check the Job status (查看 Job 状态)
   kubectl get vcjob gang-job-demo

   # Check the Pods (should be Running or Pending together)
   # 查看 Pod 状态（应同时处于 Running 或 Pending 状态）
   kubectl get pods -l volcano.sh/job-name=gang-job-demo
   ```
