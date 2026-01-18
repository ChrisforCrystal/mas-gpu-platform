# Enterprise GPU Platform Architecture: From "Toy" to "Production"

我们刚才在 Kind 上“手搓”的三个组件（Device Plugin, Scheduler, Webhook），实际上精准对应了企业级 GPU 平台的三大核心支柱。

以下是将我们的“Demo 组合”映射到“生产级组合（Phase 1-4）”的完整架构蓝图。

## 1. 核心映射表 (The Mapping)

| 我们刚才写的代码 (Prototype)  | 对应的企业级组件 (Production) | 核心作用 (Why?)                                                                                                                         |
| :---------------------------- | :---------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------- |
| **Mock Device Plugin**        | **Hami (Project-HAMI)**       | **资源虚拟化与切分**。<br>Hami 不仅上报资源，还利用 `LD_PRELOAD` 劫持 CUDA API，实现**真**显存隔离和算力限制（1%粒度）。                |
| **Custom Bin-pack Scheduler** | **Volcano**                   | **复杂调度策略**。<br>Volcano 不仅做 Bin-packing（装箱），还提供 Gang Scheduling（全家桶启动，防死锁）和 Fair-Share（多租户公平调度）。 |
| **Virtual GPU Webhook**       | **Hami-Mutating-Webhook**     | **无感注入**。<br>Hami 的 Webhook 负责把 `libcuda.so` 的拦截层注入到你的容器里，不仅模拟显存，是真正在管理显存。                        |
| _(None)_                      | **Kueue**                     | **全局配额与借用**。<br>这在单集群 Demo 很难体现，但在企业里，它是“部门间算力借调”的关键（如：搜索组晚上借用广告组的闲置 GPU）。        |
| _(None)_                      | **LWS (LeaderWorkerSet)**     | **训练任务编排**。<br>管理 PyTorch 分布式任务的“原子性”，Leader 挂了全组重启，保证训练一致性。                                          |

---

## 2. 企业级算力平台的“任务生命周期” (The Life of a GPU Job)

我们在企业落地时，这套组合拳是这样协同工作的：

### Step 1: 提交与配额 (Kueue)

- **用户行为**: 用户提交一个 `PyTorchJob` 或 `LWS` 训练任务。
- **企业痛点**: 只有 10 张卡，A 部门占了 8 张，B 部门想用 4 张怎么办？
- **解决方案 (Kueue)**: Kueue 拦截这个 Job。如果 B 部门配额不够，Job 进入 **Suspend（挂起）** 状态排队。一旦 A 部门任务结束，Kueue 才会把任务放行给 K8s。**它解决了“排队”问题。**

### Step 1.5: 拓扑感知与 NUMA 亲和 (Topology Awareness)

- **性能痛点**: 训练数据路径是 `Disk -> CPU -> RAM -> PCIe -> GPU`。
  - **Bad Case**: 数据在 CPU Socket 0 的内存里，却要拷给插在 CPU Socket 1 上的 GPU。数据必须跨越 QPI/UPI 总线，**带宽减半，延迟倍增**，导致 GPU 经常空转等数据 (Starvation)。
- **解决方案 (Scheduler + Device Plugin)**:
  - **Device Plugin**: 上报时不仅上报显存，还上报该 GPU 归属的 NUMA Node ID (比如 `gpu-0` 属于 `numa-0`)。
  - **Scheduler**: 在 `Score` 阶段，优先把 Pod 调度到 CPU 和 GPU 在同一个 NUMA Node 的节点；或者如果 Pod 要用多卡，优先选 NVLink 互联的那一组。
  - **效果**: 确保数据传输走最短路径 (Local Access)，训练速度提升 10%~30%。

### Step 2: 批量调度与亲和性 (Volcano)

- **系统行为**: Job 被放行，生成了 4 个 Pod（1 Leader + 3 Worker）。
- **企业痛点**: 只有 3 张空闲卡，K8s 默认调度器启动了 3 个 Pod，第 4 个 Pending。结果前 3 个占着茅坑不拉屎（等第 4 个），导致死锁。
- **解决方案 (Volcano)**: Volcano 识别到这是 `PodGroup`。如果不满足 `minAvailable: 4`，它**一个都不调度**。直到集群空出 4 张卡，它才统一下发。**它解决了“死锁”问题。**

### Step 3: 虚拟化与显存隔离 (Hami)

- **系统行为**: Pod 被调度到了 Node 上。Pod 申请 `nvidia.com/gpu: 0.5`（只需半张卡）。
- **企业痛点**: K8s 原生只支持整卡分配。这张 A100 80G 显卡被一个只用了 4G 显存的小模型占用了，浪费 76G。
- **解决方案 (Hami)**: Hami 的 Webhook 注入拦截库。Pod 启动后，它只能看到 40G 显存（逻辑显存）。同一张物理卡上可以再跑一个申请 0.5 GPU 的任务。**它解决了“利用率低”问题。**

### Step 4: 故障自愈 (Agent + LWS)

- **系统行为**: 训练跑了一半，物理 GPU 出现 ECC 校验错误（硬件故障）。
- **企业痛点**: 任务直接报错挂死，或者卡住不动。需要运维半夜起来驱逐节点，用户重新提交任务。
- **解决方案 (Agent + LWS)**:
  1.  **Agent** 监控到 DCGM XID 错误，自动 Cordon 节点。
  2.  **LWS** 发现 Worker 挂了，自动重启整个 Group（不仅仅是 Worker），加载最近的 Checkpoint。
  3.  Volcano 重新调度 Pod 到健康节点。
      **它实现了“无人值守续训”。**

---

## 3. 落地建议 (Action Plan)

如果您要在企业落地这套方案，我建议的路线是：

1.  **Level 1 (资源池化)**: 部署 **Hami**。
    - 先把所有 GPU 纳管起来，支持 vGPU 切分。这是降本增效最立竿见影的。
2.  **Level 2 (稳定训练)**: 部署 **Volcano + LWS**。
    - 如果你们有大模型训练需求，这两个是必须的，解决死锁和拓扑感知问题。
3.  **Level 3 (多租户运营)**: 部署 **Kueue**。
    - 当你们有多个部门抢资源时，用 Kueue 做借用和抢占。
4.  **Level 4 (智能运维)**: 部署 **Agent**。
    - 最后再做自动巡检和故障自愈。

我们在 `deploy-reference/` 目录下的所有脚本，就是为此准备的。您可以把 `deploy-reference` 重命名回 `deploy`，然后按 Phase 顺序部署即可。
