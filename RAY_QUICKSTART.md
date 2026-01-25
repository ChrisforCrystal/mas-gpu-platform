# 🚀 Ray & KubeRay 极速上手指南

本文档专为 **算法工程师 (User)** 和 **平台工程师 (Admin)** 编写，旨在通过两个视角，阐述如何在 Kubernetes 平台上使用 Ray 进行异构算力调度。

---

## 👩‍💻 视角一：我是算法工程师 (Algorithm Engineer)

> **你的目标**: 我不关心 K8s 是什么，我只想我的 Python 代码能跑在 GPU 上，甚至是一个函数在 L4 上跑，另一个函数在 A100 上跑。

### 1. 核心思维转变

不要把 Ray 想象成“一台服务器”，把它想象成 **"一种无限的 Python 资源"**。
你写的不是“单机代码”，而是 **"分布式原语"**。

### 2. 实战 Demo 代码

请直接参考项目中的演示脚本：

> 📄 [deploy-reference/training/ray_heterogeneous_demo.py](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/ray_heterogeneous_demo.py)

#### 关键语法速查

| 需求                      | Python 写法 (Ray Decorator)          | 底层逻辑                      |
| :------------------------ | :----------------------------------- | :---------------------------- |
| **我要跑个 CPU 任务**     | `@ray.remote(num_cpus=2)`            | Ray 找一个空闲 CPU 核给你     |
| **我要用普通 GPU**        | `@ray.remote(num_gpus=1)`            | Ray 找任意一张 GPU 给这个函数 |
| **我要做生图 (便宜卡)**   | `@ray.remote(resources={"L4": 1})`   | Ray 调度到 L4 节点池          |
| **我要训练大模型 (贵卡)** | `@ray.remote(resources={"A100": 8})` | Ray 必须申请整台 A100 机器    |

### 3. 如何连接集群

```python
import ray

# 场景 A: 你的代码跑在 K8s Pod 里 (最常用)
# Ray 会自动探测地址，不需要填参数
ray.init()

# 场景 B: 你在本地笔记本 via Port-Forward
# kubectl port-forward svc/ray-head 10001:10001
ray.init(address="ray://localhost:10001")
```

---

## 👷‍♂️ 视角二：我是平台工程师 (Platform/K8s Engineer)

> **你的目标**: 维护底座稳定性，确保 Ray 的资源池是能够自动扩缩容的，并且能纳管不同型号的硬件 (L4/A100)。

### 1. 核心架构: KubeRay Operator

Ray 在 K8s 上是通过 Operator 模式运行的。
你不需要手动创建 Pod，你只需要维护 CRD (Custom Resource Definition)。

### 2. 部署清单 (Manifest)

请研读这份核心配置文件：

> 📄 [deploy-reference/training/ray-cluster.yaml](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/ray-cluster.yaml)

#### 关键配置项解析

```yaml
# 1. 异构资源池定义 (Heterogeneous Groups)
workerGroupSpecs:
  # -> 便宜的资源池
  - groupName: gpu-group-l4
    replicas: 2
    template:
      resources: { nvidia.com/gpu: 1 } # 这里向 K8s 申请物理卡
      # Ray 启动参数里会自动带上 --resources='{"L4": 1}'

  # -> 昂贵的资源池
  - groupName: gpu-group-a100
    replicas: 1
    template:
      resources: { nvidia.com/gpu: 8 }
      # Ray 启动参数会自动标记 --resources='{"A100": 8}'
```

### 3. 你需要关注的监控指标

作为 Admin，你需要配置 Prometheus 监控：

1.  **Pending Tasks**: 如果这个指标飙升，说明资源池不够了，K8s 需要扩容 (Cluster Autoscaler)。
2.  **Object Store Memory**: Ray 的共享内存使用率。如果满了，Python 程序会 OOM Crash。
3.  **GCS Health**: Ray Global Control Store (头节点数据库) 必须活着，否则整个集群脑裂。

---

## 🤝 协作流程 (Workflow)

1.  **Admin** 部署 `ray-cluster.yaml`，集群就绪。
2.  **User** 编写 `ray_demo.py`，打上资源标签。
3.  **Ray Scheduler** 收到 Python 请求，查看现有资源池。
    - 如果有空闲 `L4`，直接调度。
    - 如果没有，Python 任务 **Pending**。
4.  _(可选高阶)_ **K8s Autoscaler** 看到 Pod Pending，自动购买新的云服务器加入集群。
5.  **Ray** 发现有新节点加入，任务开始执行。

---

## 🧭 技术深海 (Technical Deep Dive)

很多 Infra 工程师会问：**"Python 代码里的 'L4' 到底是怎么变成物理机上的调度的？"**
这里有一个严密的**四层传导链条**：

1.  **物理层 (Physical Layer)**
    - 机器上贴着标签：`accelerator: nvidia-l4` (通常由云厂商或运维打标)。
2.  **K8s 调度层 (Infrastructure Layer)**
    - YAML 配置：`nodeSelector: {accelerator: nvidia-l4}`
    - YAML 配置：`schedulerName: mas-scheduler` (Volcano)
    - **作用**：Volcano 看到这个 Pod，只会把它放到有 L4 标签的机器上。
3.  **Ray 胶水层 (Glue Layer)**
    - YAML 配置：`rayStartParams: {resources: '"{\"L4\": 1}"'}`
    - **作用**：Pod 启动后，Ray 进程给自己打上 "L4" 的逻辑标签。
4.  **应用层 (Application Layer)**
    - Python 代码：`@ray.remote(resources={"L4": 1})`
    - **作用**：Ray 调度器看到这个任务，只会被分配到打过 "L4" 逻辑标签的进程里。

**缺失任何一环，调度链条都会断裂，导致任务 Pending。**
