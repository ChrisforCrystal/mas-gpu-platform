# Enterprise AI Infrastructure Architecture Panorama

This document visualizes the full stack of the AI Platform, strictly aligned with the "Architect's View" of the hierarchy, from the Agentic Application down to the Silicon.

## 🏗️ The 6-Layer Enterprise AI Stack

```mermaid
graph TB
    subgraph L6_AGENT["L6: Agentic Application (The 'Brain' - CPU Bound)"]
        LangGraph["LangGraph / Multi-Agent"]
        Temporal["Temporal (State Management)"]
        Context["Context Manager"]
        style LangGraph fill:#e1f5fe
    end

    subgraph L5_RUNTIME["L5: Model Runtime (The Gateway - Memory Bound)"]
        vLLM["vLLM / TGI"]
        PagedAttn["PagedAttention<br/>(Solving Fragmentation)"]
        Tensor["Tensor <-> Text"]
        style vLLM fill:#fff9c4
    end

    subgraph L4_FRAMEWORK["L4: Distributed Framework (The Black Box)"]
        subgraph Training_Strategies["Splitting Strategies"]
            TP["Tensor Parallel (TP)<br/>[NVLink Bound]"]
            PP["Pipeline Parallel (PP)<br/>[Latency Bound]"]
            DP["Data Parallel (DP)<br/>[RoCE/IB Bound]"]
        end
        Megatron["Megatron-LM"]
        DeepSpeed["DeepSpeed"]
        style TP fill:#ffccbc
    end

    subgraph L3_ORCH["L3: Orchestration (Resource Mapping)"]
        KubeRay["KubeRay (Ray on K8s)"]
        Volcano["Volcano (Gang Scheduling)<br/>[All-or-Nothing]"]
        K8s["Kubernetes Control Plane"]
        style Volcano fill:#e1bee7
    end

    subgraph L1_L2_HW["L1 & L2: Hardware & Driver (The Physics)"]
        subgraph Intra_Node["Intra-Node (Single Box)"]
            H100["H100 / H800 GPU"]
            NVLink["NVLink (900GB/s)<br/>[For TP Traffic]"]
        end
        subgraph Inter_Node["Inter-Node (Cluster)"]
            IB["InfiniBand / RoCE v2<br/>[400Gbps]"]
            NIC["RDMA NIC"]
        end
        MemWall["The Memory Wall<br/>(HBM Bandwidth Limit)"]
        style NVLink fill:#ffab91
        style IB fill:#90caf9
    end

    %% Key Interactions
    L6_AGENT -- "HTTP/Target" --> L5_RUNTIME

    L5_RUNTIME -- "Inference" --> L1_L2_HW
    L4_FRAMEWORK -- "Training" --> L1_L2_HW

    L3_ORCH -- "Pods/Actors" --> L1_L2_HW

    %% Architect's Insights
    TP -.-> NVLink
    DP -.-> IB
    PP -.-> IB
    PagedAttn -.-> MemWall
```

## 🧠 Architect's Core Exam Points

### 1. The "Split" Dilemma (L4 -> L1)

- **Why use NVLink for TP?**: Tensor Parallelism (TP) requires synchronizing gradients _during_ every matrix multiplication. The communication frequency is extremely high.
  - **Rule**: TP traffic **MUST** stay within a single node (NVLink @ 900GB/s).
- **Why use InfiniBand for DP/PP?**:
  - **DP** only syncs once per step.
  - **PP** only syncs at layer boundaries.
  - **Rule**: These can span across nodes using Ethernet/IB (400Gbps), which is slower than NVLink but sufficient.

### 2. The "Fragmentation" Trap (L5)

- **Problem**: Without PagedAttention, requests reserve contiguous HBM even if they don't use it.
- **Result**: 20% effective utilization, 80% waste. Expensive H100s spin idly.
- **Solution**: **vLLM (PageAttention)** manages HBM like OS Virtual Memory (4KB pages), boosting throughput 4x.

### 3. The "Deadlock" Risk (L3)

- **Problem**: A 100-GPU training job gets 99 GPUs. Default K8s schedules them. They sit there waiting for the last 1 forever (Deadlock), while blocking others.
- **Solution**: **Volcano / Kueue (Gang Scheduling)** ensures "All-or-Nothing".

### 4. The "State" Challenge (L6)

- **Problem**: Agents are complex state machines with long contexts.
- **Solution**: **LangGraph / Temporal** manages the workflow state, while offloading the heavy compute to L5.
