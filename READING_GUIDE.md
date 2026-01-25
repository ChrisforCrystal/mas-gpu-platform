# 🗺️ AI 基础设施代码库阅读指南

本指南旨在带你从 **"业务逻辑"** 一路下潜到 **"硅基芯片"** (L6 -> L1)。请跟随这个路径，理解一个请求是如何从最上层的智能体 (Agent)，一步步转化为 GPU 内核 (Kernel) 运算的。

---

## 🧠 L6: 智能体应用层 (Agentic Application - "大脑")

**核心关注**: 复杂逻辑、状态管理、检索增强 (RAG)。

- **起点**: [`pkg/rag-engine/graph_rag.py`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/rag-engine/graph_rag.py)
  - **看什么**: `hybrid_retrieve` 函数。
  - **核心概念**: 观察它如何在把上下文发给 LLM 之前，结合 **"向量搜索"** (模糊语义) 和 **"图搜索"** (结构化知识)。这是 CPU 密集的各种“脏活累活”协调层。

---

## ⚡ L5: 模型运行时层 (Model Runtime - "网关")

**核心关注**: 吞吐量 (Throughput)、延迟 (Latency)、显存碎片管理。

- **第一步**: [`pkg/inference-engine/vllm/runner.py`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/inference-engine/vllm/runner.py)
  - **看什么**: `LLM(...)` 初始化配置。
  - **核心概念**: 重点看 `block_size` 和 `gpu_memory_utilization`。这就是 **PagedAttention** 的实战——像操作系统管理内存页一样管理 HBM 显存，彻底消灭碎片。
- **第二步**: [`pkg/inference-engine/sglang/worker.py`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/inference-engine/sglang/worker.py)
  - **看什么**: `multi_turn_chat` 函数。
  - **核心概念**: **RadixAttention (前缀缓存)**。注意 "System Prompt" 只定义了一次。SGLang 会把这个前缀缓存成一棵 Trie 树，后续的用户对话直接复用，不需要重算。

---

## 📦 L4: 分布式框架层 (Distributed Framework - "蓝图")

**核心关注**: 并行策略 (TP/DP/PP)、模型切分。

- **第一步**: [`deploy-reference/training/megatron-lws.yaml`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/megatron-lws.yaml)
  - **看什么**: `mas.com/tp-size: "8"` 注解以及 Pod Affinity 配置。
  - **核心概念**: **拓扑映射 (Topology Mapping)**。我们强行把 TP=8 的 Pod 锁死在 **同一台物理机** 上，因为它们之间需要走 NVLink 高速互联。
- **第二步**: [`deploy-reference/training/jax-gspmd.yaml`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/jax-gspmd.yaml)
  - **看什么**: 纯粹的 "Job" 定义。
  - **核心概念**: **基于编译器的自动并行**。这是 Google 的流派。不像 Megatron 需要人工排线，JAX 只需申请资源，XLA/GSPMD 编译器会自动把模型“切碎”分发到集群。
- **第三步**: [`deploy-reference/training/deepspeed-zero.json`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/deepspeed-zero.json)
  - **看什么**: `zero_optimization.stage: 3`。
  - **核心概念**: **显存卸载 (Memory Offloading)**。本质是用 **网络带宽** (频繁的 AllGather 通信) 换取 **显存容量** (把权重卸载到 CPU 内存)。

---

## 🎼 L3: 编排调度层 (Orchestration - "指挥官")

**核心关注**: 资源调度、Gang (帮派)、队列。

- **第一步**: [`deploy-reference/training/ray-cluster.yaml`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/training/ray-cluster.yaml)
  - **看什么**: `workerGroupSpecs` 里不同的 GPU 型号 (L4 vs A100)。
  - **核心概念**: **异构任务编排**。Ray 允许 Python 代码说 "我只要 0.5 张 GPU" 或者 "我要这个任务跑在 TPU 上"，这对复杂的 Agent 流程非常关键。
- **第二步**: [`deploy-reference/demo/deepseek-lws.yaml`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/deploy-reference/demo/deepseek-lws.yaml)
  - **看什么**: `LeaderWorkerSet` 的结构。
  - **核心概念**: **原子生命周期**。让 K8s 明白 "Head" 和 "Worker" 是**一根绳上的蚂蚱**，必须同生共死，作为一个单元部署。

---

## 🛣️ L1 & L2: 硬件与协议层 (Hardware & Protocols - "物理法则")

**核心关注**: 互联协议、直接内存访问 (DMA)、带宽瓶颈。

- **第一步**: [`pkg/gpu-ops/topology_check.py`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/gpu-ops/topology_check.py)
  - **看什么**: 脚本如何审计 "NV" (NVLink) 和 "SYS" (PCIe) 连接。
  - **核心概念**: **拓扑感知**。如果你在 "SYS" 连接上跑训练任务，性能会直接崩盘。
- **第二步**: [`pkg/kernels/nccl_demo.cu`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/kernels/nccl_demo.cu)
  - **看什么**: `ncclAllReduce` 调用。
  - **核心概念**: **集合通信 (Collective Communication)**。这小小的一行代码，就是把你几百万的 InfiniBand 网络跑满的罪魁祸首。
- **第三步**: [`pkg/kernels/gds_loader.cu`](file:///Users/jiwn2/dev/masallsome/mas-gpu-schduler/pkg/kernels/gds_loader.cu)
  - **看什么**: `cuFileRead`。
  - **核心概念**: **GPUDirect Storage**。数据从 NVMe 硬盘直接飞进 GPU 显存，CPU 完全不需要插手。

---

### 💡 写给架构师的最后思考

当你顺着这个列表往下读时，请注意**抽象层级 (Abstraction Level)** 是如何迅速下降的：

- 在 **L6/L5**，我们谈论的是 "文本" (Text) 和 "上下文" (Context)。
- 在 **L4**，我们谈论的是 "张量" (Tensors) 和 "梯度" (Gradients)。
- 在 **L3**，我们谈论的是 "Pod" 和 "Device"。
- 在 **L1**，我们谈论的是 "内存地址" (Addresses) 和 "PCIe 通道" (Lanes)。

**一个顶级的 AI Infra 架构师，必须能在几秒钟内，在大脑中自如地穿梭于这所有的层级之间。**
