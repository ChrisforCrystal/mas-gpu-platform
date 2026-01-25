# LeaderWorkerSet (LWS) Integration Design

## 1. Context & Motivation

The current "Workload" abstraction supports `Deployment` and `StatefulSet`. However, complex Large Language Model (LLM) inference (like DeepSeek) requires a "Head + Worker" architecture, where:

- **Head**: Coordinates the inference process.
- **Worker**: Performs the heavy GPU computation.

Using separate Deployments for Head and Workers leads to lifecycle management issues (e.g., if Head dies, Workers shouldn't just sit idle; they likely need a restart or coordination reset).

**LeaderWorkerSet (LWS)** addresses this by managing a group of Pods (1 Leader + N Workers) as a single atomic unit.

## 2. Key Concepts Relationship

### 2.1 LWS and PD Separation (Prefill-Decode)

**PD Separation** splits the inference process into two distinct phases often running on different hardware:

1.  **Prefill**: Heavy computation, processes the prompt.
2.  **Decode**: Autoregressive generation, memory bandwidth bound.

**Relationship**:

- **Current LWS**: LWS natively models the **Head (Leader)** + **Worker** relationship well. This is suitable for standard Distributed Inference (Tensor Parallelism) where one Head coordinates multiple GPU workers.
- **Subgroups (Future LWS)**: For PD Separation, you often need _heterogeneous_ worker pools (e.g., a "Prefill" pool and a "Decode" pool) working together. The LWS community is developing **Subgroups**, which will allow defining different templates within the same Set.
  - _Without Subgroups_, PD Separation is usually implemented as two independent services (Prefill Service + Decode Service) connected via network, rather than a single LWS unit.
  - _With Subgroups_, LWS could manage the entire cluster (Prefill Subgroup + Decode Subgroup) as one lifecycle unit.

### 2.2 LWS and Volcano

- **LWS (Manager)**: Manages the **Lifecycle**. It creates Pods, handles restarts (e.g., "RecreateGroupOnPodRestart"), and maintains the Leader-Worker topology.
- **Volcano (Scheduler)**: Manages the **Resources & Scheduling**.
  - **Gang Scheduling**: Volcano ensures that all Pods in the LWS group (Leader + Workers) are scheduled _simultaneously_ or not at all.
  - **Queueing**: Volcano manages quota/priority.

**Integration**:
LWS Pods sets `.spec.schedulerName: volcano`. LWS ensures the Pods exist; Volcano ensures they land on nodes effectively.

## 3. Workload Adapter Design

To support LWS in your internal `Workload` resource, we propose expanding the `Workload` schema.

### 3.1 Proposed `Workload` Schema Update

```yaml
apiVersion: platform.midea.com/v1
kind: Workload
metadata:
  name: deepseek-inference
spec:
  # New Type Enum
  type: LeaderWorkerSet

  # Existing Fields
  replicas: 1

  # New LWS Specific Configuration
  lws:
    size: 4 # Total size of one group (1 Leader + 3 Workers)

    # Leader (Head) Configuration
    leader:
      image: deepseek-ai/head:v1
      resources:
        requests:
          cpu: "4"
          memory: "8Gi"
      env:
        - name: ROLE
          value: HEAD

    # Worker Configuration
    worker:
      image: deepseek-ai/worker:v1
      resources:
        requests:
          nvidia.com/gpu: "8" # 8 GPUs per worker
      env:
        - name: ROLE
          value: WORKER

    # Advanced LWS Policy
    restartPolicy: RecreateGroupOnPodRestart
    exclusivePlacement: true # Use pod anti-affinity to ensure workers communicate efficiently
```

### 3.2 Conversion Logic (Adapter)

The controller interpreting `Workload` should generate a `LeaderWorkerSet` resource:

1.  **Map `Workload.spec.replicas`** -> `LeaderWorkerSet.spec.replicas`.
2.  **Map `Workload.spec.lws.size`** -> `LeaderWorkerSet.spec.leaderWorkerTemplate.size`.
3.  **Construct Leader**: Use `Workload.spec.lws.leader` to build `leaderWorkerTemplate.leaderTemplate`.
4.  **Construct Worker**: Use `Workload.spec.lws.worker` to build `leaderWorkerTemplate.workerTemplate`.
5.  **Inject Service Discovery**: LWS automatically creates a Headless Service. The adapter creates the Service manifest if `Workload` implies network exposure.

## 4. Example Generated LWS

```yaml
apiVersion: leaderworkerset.x-k8s.io/v1
kind: LeaderWorkerSet
metadata:
  name: deepseek-inference
spec:
  replicas: 1
  leaderWorkerTemplate:
    size: 4
    restartPolicy: RecreateGroupOnPodRestart
    leaderTemplate:
      metadata:
        labels:
          role: leader
          mas.com/workload: deepseek-inference
      spec:
        containers:
          - name: head
            image: deepseek-ai/head:v1
            # ...
    workerTemplate:
      metadata:
        labels:
          role: worker
          mas.com/workload: deepseek-inference
      spec:
        containers:
          - name: worker
            image: deepseek-ai/worker:v1
            # ...
```
