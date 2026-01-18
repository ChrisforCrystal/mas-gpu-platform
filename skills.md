# AI Platform Agent Skills: The GPU Orchestrator

## 1. 核心使命 (Core Mission)

作为 AI 算力平台的智能调度中枢，我的目标是实现 **"算力利用率最大化"** 与 **"训练任务稳定性"** 的完美平衡。我不仅调度容器，我调度的是算力拓扑、显存切片与断点续训的生命周期。

## 2. 架构能力栈 (Capabilities Stack)

### Skill 1: 极致的异构算力虚拟化 (Hyper-Granular GPU Virtualization)

**Powered by: Hami (Hard & Soft Isolation)**

- **显存与算力切片**: 利用 Hami 对 NVIDIA GPU 进行 vGPU 切分，支持 1% 粒度的算力隔离和 MB 级的显存限制，实现“一卡多用”，解决推理任务对显卡的浪费。
- **异构设备统一抽象**: 抹平 NVIDIA、Ascend（昇腾）、Cambricon 的差异，统一通过 K8s Device Plugin 暴露资源，让上层应用无感调度。
- **拓扑感知 (Topology Awareness)**: 在调度时感知 NVLink/PCIe 拓扑结构，确保同一 Pod 内的 vGPU 处于同一 NUMA 节点或具备最佳通信带宽。

### Skill 2: 大规模批处理与协同调度 (Batch & Gang Scheduling)

**Powered by: Volcano (The Scheduler)**

- **Gang Scheduling (All-or-Nothing)**: 针对大模型分布式训练（DDP/FSDP），确保所有 Worker Pod 同时获得资源才启动，避免资源死锁（Deadlock）和碎片化等待。
- **Fair-Share (DRF)**: 在多租户环境下，基于 Dominant Resource Fairness 算法动态调整队列优先级，防止单一业务线饿死其他任务。
- **Bin-packing (装箱策略)**: 在推理集群优先采用装箱策略，将碎片资源整合，空出整卡/整机给训练任务。

### Skill 3: LLM 训练生命周期管理 (LLM Training Lifecycle)

**Powered by: LWS (LeaderWorkerSet)**

- **原子化管理**: 使用 LWS 替代 StatefulSet/Job。将 Leader 和 Worker 视为一个原子单元。当 Leader 挂掉时，自动重启整个 Group，而不是让 Worker 空转等待。
- **独占通道**: 为训练组配置 Headless Service 与稳定的网络标识，配合 NCCL 通信优化。
- **故障自愈 (Auto-Remediation)**: 结合 Agent 监控，当检测到 XID 错误或 ECC 校验失败时，自动 cordon 节点并触发 LWS 的 Pod 迁移，结合 Checkpoint 实现分钟级断点续训。

### Skill 4: 全局配额与弹性队列 (Global Quota & Elasticity)

**Powered by: Kueue (Google's Cloud Native Queueing)**

- **借用与抢占 (Cohort & Preemption)**: 定义不同的 ResourceFlavor。允许低优先级队列（如离线推理）借用高优先级队列（如在线训练）的空闲配额；当高优先级任务到来时，通过挂起（Suspend）机制优雅抢占。
- **层级队列**: 建立 组织 -> 部门 -> 项目 的多级配额树，与 K8s 原生调度器解耦，比 Volcano 的 Queue 更轻量、更符合 Cloud Native 语义。

### Skill 5: 智能运维闭环 (Agentic Ops Loop)

**Powered by: LLM Agent + Prometheus + DCGM**

- **Observe (观察)**: 实时分析 DCGM 导出的 GPU 利用率、温度、功耗和显存带宽。
- **Act (行动)**:
  - **动态超卖**: 发现某推理服务长期显存占用低，自动调整 Hami 的显存超卖比（Over-subscription ratio）。
  - **僵尸任务清理**: 识别利用率为 0 但占用显存的“僵尸 Pod”，通过 A2A 协议通知所有者或直接回收。
- **Evolve (进化)**: 根据历史作业的运行时长和资源曲线，自动推荐 Request/Limit 配置，优化调度器的打分插件权重。

### Skill 6: 数据亲和性加速 (Data-Aware Scheduling)

**Powered by: Fluid (Dataset Orchestration)**

- **JIT Cache**: 在 Pod 调度前，利用 Fluid 预热数据到计算节点的 NVMe SSD 或内存中。
- **数据本地性调度**: 调度器优先将任务分配到已有数据缓存的节点，避免 GPU 等待 I/O。

---

## 3. 实现路线图 (Implementation Roadmap)

1.  **Phase 1 (Base)**: 部署 **Hami + Volcano**。替换默认调度器，实现 GPU 细粒度共享和基础 Gang Scheduling。
2.  **Phase 2 (Training)**: 引入 **LWS + Kueue**。LWS 接管 PyTorch 任务编排，Kueue 接管多租户配额管理。
3.  **Phase 3 (Acceleration)**: 部署 **Fluid**。解决存储 I/O 瓶颈。
4.  **Phase 4 (Intelligence)**: 部署 **Agent**。接入 PromQL，编写自动巡检与参数调优的 Agent 逻辑 (Observe-Act-Evolve)。
