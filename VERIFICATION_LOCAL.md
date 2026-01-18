# Local Kind Verification Guide (本地 Kind 验证指南)

This guide helps you verify the entire GPU scheduling stack on your local machine (Mac M1/M2/Intel) using a Kind cluster. No physical GPU is required.
本指南帮助您在本地机器（Mac）上使用 Kind 集群验证整套 GPU 调度栈。无需物理 GPU。

---

## 1. Prerequisites (前置准备)

Ensure you have the following installed:
确保您已安装：

- **Docker Desktop** (Running)
- **Kind**: `brew install kind`
- **Kubectl**: `brew install kubectl`
- **Go**: `brew install go` (v1.20+)

---

## 2. Setup Cluster (搭建集群)

Wait for the loop to complete.
等待循环完成。

```bash
# Clean up old cluster
kind delete cluster --name mas-gpu

# Create new cluster
kind create cluster --name mas-gpu
```

---

## 3. Build & Deploy Components (构建与部署组件)

We will build the components and load them into Kind.
我们将构建组件并将其加载到 Kind 中。

### A. Deploy Mock Device Plugin (部署 Mock 插件)

This makes your Node announce 8 GPU cards.
这会让您的节点宣称拥有 8 张 GPU 卡。

```bash
# 1. Build & Load Image
make build-plugin load-kind

# 2. Deploy to K8s
make deploy-plugin

# 3. Verify
kubectl get nodes -o json | grep "mas.com/mock-gpu"
# Expected Output: "mas.com/mock-gpu": "8"
```

### B. Deploy Webhook (部署 Webhook)

This injects sidecars to simulate GPU memory pressure.
这会注入 Sidecar 以模拟 GPU 显存压力。

```bash
# 1. Build & Load Image
make build-webhook load-kind

# 2. Deploy (Auto-generate certs)
make deploy-webhook

# 3. Verify
kubectl get pods -n kube-system -l app=mas-webhook
# Expected Output: Running
```

### C. Deploy Custom Scheduler (部署自定义调度器)

This deploys our custom scheduler (with leader election disabled for local demo).
这会部署我们的自定义调度器（本地演示中已关闭选主）。

```bash
# 1. Build & Load Image
make build-scheduler load-kind

# 2. Deploy
make deploy-scheduler

# 3. Verify
kubectl get pods -n kube-system -l component=mas-scheduler
# Expected Output: Running
```

---

## 4. Run End-to-End Demo (运行端到端演示)

Now comes the fun part. We will simulate a full AI training job workflow.
现在是最有趣的部分。我们将模拟一个完整的 AI 训练任务工作流。

```bash
# Run the automated demo script
./deploy-reference/demo/run_demo.sh
```

**What to watch for (观察点):**

1.  **Quota**: Did it create the Queue? (创建了队列吗？)
2.  **Job**: Did `kubectl get pods` show Running? (Pod 跑起来了吗？)
3.  **Injection**: `kubectl describe pod xxx` should show `gpu-simulator-sidecar`. (Sidecar 注入了吗？)
4.  **Allocation**:
    ```bash
    kubectl logs <leader-pod-name> -c training-container | grep MOCK_GPU
    # Should see: MOCK_GPU_IDS=[mock-gpu-0]
    ```

---

## 5. Test Scheduler Logic (测试调度逻辑)

## 5. Test Scheduler Logic (测试调度逻辑)

We have successfully deployed the **Custom Scheduler**. We can now observe how it interacts with the Agent.
我们已经成功部署了 **自定义调度器**。现在我们可以观察它与 Agent 的交互。

### A. Run Agent (运行 Agent)

Run the Python agent locally. It will talk to your Kind cluster via `~/.kube/config`.
在本地运行 Python Agent。它会通过 `~/.kube/config` 连接到您的 Kind 集群。

```bash
# In a new terminal
cd deploy/phase4-intelligence/agent
python main.py
```

### B. Observe Behavior (观察行为)

1.  **Agent Log**: You should see it printing "Observing Node..."
2.  **Label Update**:
    ```bash
    kubectl get node -o show-labels | grep gpu-load
    ```
    You should see `mas.com/gpu-load=low` (because we haven't stressed it enough yet).

---

## 6. Cleanup (清理)

```bash
kind delete cluster --name mas-gpu
```
