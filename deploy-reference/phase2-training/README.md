# Phase 2: Training Support (训练支持)

This phase introduces **LeaderWorkerSet (LWS)** for managing distributed training groups and **Kueue** for global quota management and queuing.
本阶段引入 **LeaderWorkerSet (LWS)** 用于管理分布式训练任务组，以及 **Kueue** 用于全局配额管理与排队。

## Components (组件)

### 1. LeaderWorkerSet (LWS)

Replaces StatefulSet for AI Training:
替代 StatefulSet 用于 AI 训练：

- **Atomic Management**: Leader and Workers are bound. If Leader dies, the whole group restarts.
  **原子化管理**: Leader 与 Worker 绑定。若 Leader 挂掉，整个组会自动重启。
- **Exclusive Network**: Provides stable addressing for NCCL.
  **独占网络**: 为 NCCL 通信提供稳定的网络地址。

### 2. Kueue (Cloud Native Queueing / 云原生队列)

Manages Quotas across tenants:
管理多租户配额：

- **Cohorts**: Allows borrowing unused quota from other teams.
  **资源池 (Cohorts)**: 允许借用其他团队的空闲配额。
- **Preemption**: High priority jobs can preempt low priority ones.
  **抢占**: 高优先级任务可抢占低优先级任务的资源。

## Installation (安装)

1. **Install LWS (安装 LWS)**

   ```bash
   ./install_lws.sh
   ```

2. **Install Kueue (安装 Kueue)**

   ```bash
   # Note: This script attempts to use standard manifests.
   # 注意：此脚本尝试使用标准 Manifest 进行安装。
   ./install_kueue.sh
   ```

## Verification (验证)

### LWS Demo (LWS 演示)

Deploy a training group with 1 Leader and 3 Workers.
部署一个包含 1 个 Leader 和 3 个 Worker 的训练任务组。

```bash
kubectl apply -f examples/lws-training.yaml
kubectl get lws
kubectl get pods -l leaderworkerset.x-k8s.io/name=pytorch-training
```

### Kueue Demo (Kueue 演示)

Set up a ClusterQueue and LocalQueue to manage resources.
设置 ClusterQueue 和 LocalQueue 以管理资源。

```bash
kubectl apply -f examples/kueue-config.yaml
kubectl get clusterqueue
kubectl get localqueue
```
