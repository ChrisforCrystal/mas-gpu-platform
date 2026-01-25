from vllm import LLM, SamplingParams

# [架构师批注]:
# 此脚本代表第 5 层 (模型运行时 Layer)。
# 这里的核心瓶颈/约束是 "显存带宽 (Memory Bandwidth)" 和 "显存碎片化 (Fragmentation)"。

def run_vllm_service():
   # 1. 初始化引擎，并配置 PagedAttention (分页注意力) 参数
    # 这些是连接"应用层"和"基础设施层"的关键旋钮：
    llm = LLM(
        model="meta-llama/Llama-2-7b-chat-hf",

        # [基础设施]: 张量并行大小。
        # 设置为 1 表示单卡运行。如果 >1，vLLM 会自动调用 NCCL 进行多卡通信 (Ring AllReduce)。
        tensor_parallel_size=1, # 运行在 1 个 GPU 上。如果 >1，vLLM 会自动使用 NCCL 进行张量并行。

        # [核心优化]: PagedAttention 的内存块大小。
        # 类似于操作系统的 Page Size。设置为 16 表示每个块存储 16 个 Token。
        # 调整此值是为了平衡内存读取效率和减少碎片化 (Internal Fragmentation)。
        block_size=16,          # PagedAttention 的内存块大小 (16 或 32 Тоkens)。调整此参数以应对显存碎片化。

          # [资源预留]: 显存利用率。
        # 预留 90% 的 HBM (高带宽内存) 给 KV Cache。
        # 这是为了防止推理过程中因为 KV Cache 增长导致 OOM (显存溢出)。
        gpu_memory_utilization=0.90,

        # [吞吐量控制]: 最大并发序列数 (Batching)。
        # 决定了引擎一次能并行处理多少个请求。vLLM 会根据显存余量自动调度（Continuous Batching）。
        max_num_seqs=256        # 最大并发请求数 (用于动态批处理)。
    )


        # 2. 定义采样参数 (代表 "用户意图")
    # 2. Define Sampling Params (The "User Intent")
    sampling_params = SamplingParams(temperature=0.8, top_p=0.95, max_tokens=100)
 # 3. 模拟的处理循环
    # 3. Processing Loop (Simulated)
    prompts = [
        "Infrastructure is",
        "The key to training large models is",
        "PagedAttention optimizes memory by"
    ]

    # The Engine Scheduler automatically batches these.
    # It fills the "Swiss Cheese" memory holes using the Page Table.

    # 引擎调度器会自动对这些请求进行 Batch (批处理)。
    # 它利用"页表 (Page Table)"机制，将非连续的物理显存映射为连续的逻辑显存，
    # 从而填满"像瑞士奶酪一样"的显存碎片孔洞，大幅提升利用率。
    outputs = llm.generate(prompts, sampling_params)

    for output in outputs:
        prompt = output.prompt
        generated_text = output.outputs[0].text
        print(f"Prompt: {prompt!r}, Generated: {generated_text!r}")

if __name__ == "__main__":
    run_vllm_service()
