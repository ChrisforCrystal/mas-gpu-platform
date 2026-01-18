#!/bin/bash

# A script to demonstrate the full lifecycle of an AI Job in MAS GPU Platform.
# 这是一个演示 MAS GPU 平台 AI 任务全生命周期的脚本。

echo "=================================================="
echo "   MAS GPU Scheduler - End-to-End Demo"
echo "=================================================="

# 0. Clean up
# 0. 清理环境
# 删除之前的 LWS 任务和 Quota 配置，确保环境干净
echo "[0/6] Cleaning up previous demo..."
kubectl delete lws super-ai-training --ignore-not-found
kubectl delete -f deploy-reference/demo/1-kueue-quota.yaml --ignore-not-found

# 1. Setup Quota
# 1. 设置配额 (Kueue)
# 创建 ClusterQueue，配置 8 个 mock-gpu 的总配额。
# 如果没有这一步，Job 可能会因为没有 Quota 而无法启动。
echo -e "\n[1/6] Setting up Quota (Kueue)..."
echo "Creating ClusterQueue with 8 mock-gpu quota..."
kubectl apply -f deploy-reference/demo/1-kueue-quota.yaml
sleep 2

# 2. Submit Job
# 2. 提交 AI 训练任务 (LWS)
# 提交一个 LeaderWorkerSet 作业，它申请 2 个 Mock GPU (Leader 1 个 + Worker 1 个)。
echo -e "\n[2/6] Submitting AI Training Job (LWS)..."
echo "Job requests 2 Mock GPUs (1 Leader + 1 Worker)"
kubectl apply -f deploy-reference/demo/2-lws-job.yaml

# 3. Observe Kueue Admission
# 3. 观察 Kueue 准入控制
# 等待 Kueue 批准该 workload (Admitted)。
# 在真实环境中，如果没有 Quota，Job 会在这里悬停 (Suspended)。
echo -e "\n[3/6] Kueue Admission Control..."
echo "Waiting for Kueue to admit the workload..."
sleep 5
# In real Kueue environment, we would check Workload status. 
# Here we just check if Pods are created (LWS creates pods immediately but Kueue might suspend them if enabled)

# 4. Observe Webhook Injection
# 4. 验证 Webhook Sidecar 注入
# 检查 Leader Pod 是否被自动注入了 gpu-simulator-sidecar 容器。
# 如果看到了这个容器，说明我们的 Mutating Webhook 工作正常。
echo -e "\n[4/6] Verifying Webhook Sidecar Injection..."
echo "Checking Leader Pod for sidecar..."
POD_NAME=$(kubectl get pods -l leaderworkerset.sigs.k8s.io/name=super-ai-training,role=leader -o jsonpath="{.items[0].metadata.name}")
if [ -z "$POD_NAME" ]; then
    echo "Waiting for pods..."
    sleep 5
    POD_NAME=$(kubectl get pods -l leaderworkerset.sigs.k8s.io/name=super-ai-training,role=leader -o jsonpath="{.items[0].metadata.name}")
fi

echo "Pod Name: $POD_NAME"
# Check container names
kubectl get pod $POD_NAME -o jsonpath='{.spec.containers[*].name}' | grep "gpu-simulator-sidecar" && echo "✅ Sidecar Injected Successfully!" || echo "❌ Sidecar Missing!"

# 5. Observe Device Plugin Allocation
# 5. 验证 Device Plugin 分配
# 检查 Pod 里的环境变量 MOCK_GPU_IDS。
# 如果打印出了 mock-gpu-0 等 ID，说明 Device Plugin 的 Allocate 接口被成功调用了。
echo -e "\n[5/6] Verifying GPU Allocation..."
echo "Checking Environment Variables in Pod..."
kubectl logs $POD_NAME -c training-container | grep MOCK_GPU

# 6. Check Memory Usage (Real Load)
# 6. 验证真实负载压力
# 查看 Pod 的资源占用。由于 Sidecar 的存在，你应该能看到内存被真实消耗了 (例如 256Mi+)。
echo -e "\n[6/6] Verifying Real Memory Pressure..."
kubectl top pod $POD_NAME

echo "=================================================="
echo "   Demo Completed Successfully!"
echo "=================================================="
echo "You can now run 'python deploy/phase4-intelligence/agent/main.py' to see the Agent change node labels!"
