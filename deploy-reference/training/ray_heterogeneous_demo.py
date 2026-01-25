import ray
import time

# [架构师批注]:
# 这个脚本演示了 Ray 如何在同一段代码里，把不同的任务调度到完全不同的硬件资源上。
# 前提：您需要先 apply 那个 ray-cluster.yaml，让 K8s 准备好 L4 和 A100 的资源池。

def run_heterogeneous_pipeline():
    # 1. 连接到 Ray 集群 (Head Node)
    # 在 K8s 内部运行时，这就够了，它会自动找 Head。
    ray.init()
    print(">>> 已连接到 Ray 集群")

    # ==========================================
    # 任务 A: 数据预处理 (不管是 CPU 都能跑)
    # ==========================================
    @ray.remote(num_cpus=1)
    def preprocess_data(data_id):
        print(f"[CPU Worker] 正在清洗数据: {data_id}...")
        time.sleep(1) # 模拟处理时间
        return f"Cleaned_{data_id}"

    # ==========================================
    # 任务 B: 小模型推理 (指定要便宜的 L4 显卡)
    # ==========================================
    # 注意: resources={"L4": 1} 这里的 Key 必须跟 K8s 配置里的 Ray 资源标签一致
    @ray.remote(num_gpus=0.5, resources={"L4": 1}) 
    def embedding_inference(text):
        print(f"[L4 GPU Worker] 正在生成 Embedding (显存占用少)...")
        # 模拟调用 BERT/Embedding 模型
        time.sleep(0.5)
        return [0.1, 0.2, 0.9] 

    # ==========================================
    # 任务 C: 大模型微调 (必须给老子用 A100!)
    # ==========================================
    # num_gpus=8: 甚至可以要求占满一整台机器
    @ray.remote(num_gpus=8, resources={"A100": 1})
    def fine_tune_llama(dataset):
        print(f"[A100 GPU Worker] !!! 启动重型训练 !!!")
        print(f"检测到 8 张 A100 卡，开启 NVLink 通信...")
        # 模拟 Megatron 训练过程
        time.sleep(5)
        return "Model_Checkpoint_v1.pt"

    # ==========================================
    # 编排流程 (DAG)
    # Ray 最强的地方在于：这看起来像普通的 Python 串行代码，但其实是并行异步跑的。
    # ==========================================
    
    print("\n>>> Step 1: 启动 CPU 数据清洗...")
    # 发起 10 个并行任务
    data_futures = [preprocess_data.remote(i) for i in range(10)]
    
    # 等待清洗完成 (或者也可以不流式等待，直接传给下一步)
    cleaned_data = ray.get(data_futures)
    print(f"数据清洗完成: {cleaned_data[:3]}...")

    print("\n>>> Step 2: 启动 L4 Embedding 推理...")
    # 这里的 futures 可以直接传给下一个函数，Ray 会自动处理数据依赖 (Object Store)
    embedding_future = embedding_inference.remote(cleaned_data[0])

    print("\n>>> Step 3: 启动 A100 全量微调...")
    # 这个任务会一直 pending，直到 K8s 分配了昂贵的 A100 节点
    train_future = fine_tune_llama.remote(cleaned_data)
    
    result = ray.get(train_future)
    print(f"\n>>> 最终结果: {result}")

if __name__ == "__main__":
    run_heterogeneous_pipeline()
