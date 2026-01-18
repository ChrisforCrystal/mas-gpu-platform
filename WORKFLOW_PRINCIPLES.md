# GPU 算力平台全链路工作流与原理详解 (Workflow & Principles)

本文档详细阐述了 GPU 任务在 MAS 调度平台中的全生命周期，解析开源组件（Volcano, K8s, Hami）与我们的自研组件如何协同工作。
(This document explains the complete lifecycle of a GPU job within the MAS Scheduler platform, detailing how open-source components (Volcano, K8s, Hami) and our implementations work together.)

---

## 1. 系统架构 (System Architecture)

平台由三层组成 (The platform consists of three layers)：

1.  **用户层 (User Layer)**: Kueue (配额管理 Quota), LWS (训练任务编排 Training Job)
2.  **调度层 (Scheduling Layer)**: Volcano / 自研调度器 (Custom Scheduler)
3.  **节点层 (Node Layer)**: Hami (虚拟化插件 Device Plugin), Webhook (注入器), Agent (监控 Ops Agent)

---

## 2. GPU 任务的一生 (The Life of a GPU Job)

### 第一步：资源发现与上报 (Step 1: Resource Discovery & Reporting)

**负责组件 (Role)**: `Device Plugin` (Hami / Mock)

1.  **发现 (Discovery)**: 插件以 DaemonSet 形式运行在每个节点上。它调用 NVML (Nvidia Management Library) 接口检测物理 GPU。
    - _原理_: 插件调用 `nvmlDeviceGetCount` 拿到显卡数量（如 8 张）。
2.  **注册 (Registration)**: 插件通过 gRPC (`Register` API) 向本机的 **Kubelet** 注册自己。
3.  **上报 (Reporting)**: **Kubelet** 收到注册后，更新该 **Node 对象** 的状态 (`capacity`)，写入 `mas.com/gpu: 8`。
4.  **同步 (Sync)**: K8s **API Server** 接收到 Node 状态更新，**调度器** 通过 Informer 机制将最新的资源数据缓存到本地内存中。

### 第二步：任务提交与配额检查 (Step 2: Job Submission & Quota Check)

**负责组件 (Role)**: `Kueue`

1.  **提交 (Submission)**: 用户提交一个任务（如 LWS）到指定的队列（Queue），例如 `team-a-queue`。
2.  **准入检查 (Admission Check)**: Kueue 的 Webhook 拦截该任务。它检查 `team-a-queue` 在 `ClusterQueue` 中的配额是否足够（例如是否还有 2 张 GPU 的额度）。
3.  **挂起/准入 (Suspend/Admit)**:
    - 如果配额已满: 任务被标记为 **Suspended** (挂起排队)。
    - 如果配额充足: Kueue 将任务的 `.spec.suspend` 设置为 `false` (准入放行)。

### 第三步：全局调度 (Step 3: Global Scheduling)

**负责组件 (Role)**: `Volcano` / `Custom Scheduler`

1.  **Gang 检查**: 如果任务要求同时启动 4 个 Pod (`minAvailable: 4`)，调度器会等待直到集群同时也凑齐 4 个空闲槽位。（避免死锁：不会只调度 1 个 Pod 占着茅坑不拉屎）。
2.  **过滤 (Filtering)**: 调度器剔除不满足要求的节点（例如没显卡的节点，或被打上污点的节点）。
3.  **打分 (Scoring)**:
    - **装箱策略 (Bin-packing)**: 优先选择已经有点拥挤的节点（把空节点留给大任务）。
    - **Agent 反馈**: 读取 Node 标签 `mas.com/gpu-load`。
      - `low`: 加 20 分 (优先调度到真实负载低的节点，实现超卖)。
      - `high`: 扣 50 分 (避开真实负载高的节点，防止雪崩)。
4.  **绑定 (Binding)**: 调度器决定将 Pod 绑定到某个 Node（将 `nodeName` 写入 Pod Spec）。

### 第四步：虚拟化与注入 (Step 4: Virtualization & Injection)

**负责组件 (Role)**: `Webhook` (Hami-Mutating / Our Webhook)

1.  **拦截 (Interception)**: 在 Pod 配置被持久化到 Etcd 之前，Webhook 拦截该创建请求。
2.  **修改 (Mutation)**:
    - Webhook 发现 Pod 申请了 `mas.com/gpu: 1`。
    - 它注入一个 **Sidecar** 容器（或挂载 `libcuda.so` 拦截库目录）。
    - 它注入环境变量：`CUDA_VISIBLE_DEVICES=0`, `GPU_MEMORY_LIMIT=24G`。
3.  **结果**: 容器内的应用以为自己独占了一张显卡，但实际上它的 CUDA 调用会被拦截（由 Hami 控制），或者它的内存会被 Sidecar 挤占（Mock 模式）。

### 第五步：运行时执行 (Step 5: Runtime Execution)

**负责组件 (Role)**: `Kubelet` + `Container Runtime`

1.  **分配 (Allocation)**: 目标节点上的 Kubelet 发现有新 Pod 调度过来了。它调用本地 `Device Plugin` 的 `Allocate` gRPC 接口。
2.  **设备准备 (Device Setup)**: 插件返回具体的 GPU 设备 ID（例如 `UUID-GPU-1`）给 Kubelet。
3.  **容器启动 (Container Start)**: Kubelet 创建容器，并将 GPU 设备文件（`/dev/nvidia0`）挂载到容器内部。

### 第六步：闭环反馈 (Step 6: Closed-loop Feedback)

**负责组件 (Role)**: `Ops Agent`

1.  **观察 (Observe)**: Agent 轮询 DCGM 指标（利用率、显存、温度）。
2.  **行动 (Act)**:
    - 利用率低？ -> 修改 Node 标签 `gpu-load=low` -> **调度器在第三步会看到这个变化**。
    - 僵尸任务？ -> 直接杀掉 Pod。
    - 显卡过热？ -> 隔离节点 (Cordon)。

---

## 总结 (Summary)

| 阶段 (Phase)        | 核心组件 (Component) | 核心原理 (Key Principle)                                                             |
| :------------------ | :------------------- | :----------------------------------------------------------------------------------- |
| **发现 Discovery**  | Device Plugin        | **gRPC**: 告诉 Kubelet "我有硬件"。 (Tell Kubelet "I have hardware")                 |
| **准入 Admission**  | Kueue                | **配额 Quota**: 像银行一样管理额度，没钱（配额）就排队。 (Manages Quotas)            |
| **调度 Scheduling** | Volcano              | **Informer 缓存**: 拥有上帝视角，计算最优解。 (Global View & Optimization)           |
| **隔离 Isolation**  | Webhook              | **拦截 Interception**: 在最后一刻修改 Pod，注入“紧箍咒”。 (Inject limits/simulators) |
| **反馈 Feedback**   | Agent                | **控制环 Control Loop**: 读指标 -> 改对象 -> 影响调度器。 (Observe-Act Loop)         |

用户看到的是顺滑的“Serverless GPU”体验，而水面之下，是这些组件在协奏一曲复杂的资源管理之舞。
(Users see a "Serverless GPU" experience, while underneath, these components orchestrate the complex dance of resource management.)
