# Phase 3: Acceleration (加速层)

This phase deploys **Fluid**, a dataset orchestrator that brings data closer to compute.
本阶段部署 **Fluid**，一个数据集编排器，旨在将数据拉近到计算节点。

## Components (组件)

### 1. Fluid (Dataset Orchestrator / 数据集编排器)

- **JIT Cache**: Prefetches data before training starts.
  **即时缓存**: 在训练开始前预取数据。
- **Data Locality**: Schedules pods to nodes with cached data.
  **数据亲和性**: 优先将 Pod 调度到有数据缓存的节点。

## Installation (安装)

1. **Install Fluid (安装 Fluid)**

   ```bash
   ./install_fluid.sh
   ```

## Verification (验证)

### 1. Create a Dataset (创建数据集)

The example below creates a `Dataset` pointing to a public Apache mirror and backs it with an `AlluxioRuntime` using in-memory caching.
以下示例创建了一个指向公共 Apache 镜像站的 `Dataset`，并使用基于内存缓存的 `AlluxioRuntime` 提供支持。

```bash
kubectl apply -f examples/dataset.yaml
```

### 2. Check Status (检查状态)

Wait for the dataset to be bound.
等待数据集绑定完成。

```bash
kubectl get dataset demo-dataset
kubectl get alluxioruntime demo-dataset
```

### 3. Consume Data (消费数据)

Pods can now mount the PVC `demo-dataset` to access the cached data at local speed.
Pod 现在可以挂载 PVC `demo-dataset`，以本地速度访问缓存数据。
