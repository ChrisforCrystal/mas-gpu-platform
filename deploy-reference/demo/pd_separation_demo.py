
import time
import random
import uuid
from dataclasses import dataclass
from typing import List, Dict

# ==========================================
# 模拟基础设施 (Simulated Infrastructure)
# ==========================================

@dataclass
class KVCache:
    """
    模拟 KV Cache 数据块
    在真实世界中，这是一个巨大的张量 (Tensor)，可能高达几百 MB
    """
    request_id: str
    content: List[float]  # 模拟 Attention 矩阵数据
    size_mb: int

class RdmaNetwork:
    """
    模拟高速 RDMA 网络
    """
    def transfer(self, data: KVCache, from_node: str, to_node: str):
        print(f"\n[Network] 正在从 {from_node} 向 {to_node} 传输 KV Cache...")
        print(f"[Network] 数据大小: {data.size_mb} MB")
        # 模拟传输延迟：带宽很大，但也有物理延迟
        time.sleep(1) 
        print(f"[Network] 传输完成！🚀")

# ==========================================
# 角色定义 (Roles)
# ==========================================

class PrefillWorker:
    """
    P-Worker: 负责“阅读理解”
    特点：算力密集 (Compute Bound)，需要 H100
    """
    def __init__(self, name: str, network: RdmaNetwork):
        self.name = name
        self.network = network

    def process_prompt(self, prompt: str, request_id: str) -> KVCache:
        print(f"\n[{self.name}] 收到 Prompt: '{prompt[:10]}...'")
        print(f"[{self.name}] 🔥 GPU 满载运行中 (Compute Heavy)... 正在计算 Attention...")
        
        # 模拟计算耗时 (Prefill 阶段耗时)
        time.sleep(2) 
        
        # 产生 KV Cache
        cache_size = len(prompt) * 2 # 假设每个字生成 2MB Cache
        cache = KVCache(request_id, [random.random() for _ in range(10)], cache_size)
        
        print(f"[{self.name}] ✅ Prefill 完成！生成首个 Token。准备移交 Context。")
        return cache

    def send_to_decode(self, cache: KVCache, target_worker: 'DecodeWorker'):
        # 通过 RDMA 把自己的“脑力劳动成果”传给 D 节点
        self.network.transfer(cache, self.name, target_worker.name)
        target_worker.receive_cache(cache)

class DecodeWorker:
    """
    D-Worker: 负责“逐字生成”
    特点：显存宽带密集 (Memory Bound)，需要 L40S/A10
    """
    def __init__(self, name: str):
        self.name = name
        self.local_memory = {} # 模拟显存

    def receive_cache(self, cache: KVCache):
        # 接收并加载到自己的显存中
        self.local_memory[cache.request_id] = cache
        print(f"[{self.name}] 已接收 KV Cache (ID: {cache.request_id})。显存占用增加 {cache.size_mb} MB。")

    def generate_tokens(self, request_id: str):
        if request_id not in self.local_memory:
            print(f"[{self.name}] ❌ 错误：显存中没有找到对应的 KV Cache！")
            return

        print(f"[{self.name}] 🌊 开始 Decode (Token-by-Token)...")
        # 模拟逐个生成 Token
        for i in range(5):
            time.sleep(0.5) # 模拟内存读取延迟
            print(f"[{self.name}] -> 生成 Token #{i+1}")
        
        print(f"[{self.name}] ✅ 生成结束。释放显存。")
        del self.local_memory[request_id]

class Gateway:
    """
    调度中心 (Control Plane)
    负责编排整个 P -> D 的流水线
    """
    def __init__(self, p_pool: List[PrefillWorker], d_pool: List[DecodeWorker]):
        self.p_pool = p_pool
        self.d_pool = d_pool

    def handle_request(self, prompt: str):
        req_id = str(uuid.uuid4())[:8]
        print(f"--- [Gateway] 新请求 ID: {req_id} ---")

        # 1. 调度到 P 节点 (Round Robin)
        p_worker = self.p_pool[0] 
        print(f"[Gateway] 调度至 P-Worker: {p_worker.name}")

        # 2. P 节点执行 Prefill
        kv_cache = p_worker.process_prompt(prompt, req_id)

        # 3. 调度到 D 节点 (Round Robin)
        d_worker = self.d_pool[0]
        print(f"[Gateway] 调度至 D-Worker: {d_worker.name}")

        # 4. 指挥 P 把数据传给 D (KV Cache Transfer)
        p_worker.send_to_decode(kv_cache, d_worker)

        # 5. D 节点开始干活
        d_worker.generate_tokens(req_id)
        print(f"--- [Gateway] 请求 {req_id} 处理完毕 ---\n")

# ==========================================
# 主程序 (Main)
# ==========================================

if __name__ == "__main__":
    # 1. 搭建基础设施
    rdma = RdmaNetwork()
    
    # 2. 启动集群 (1个 P 节点，1个 D 节点)
    p_node = PrefillWorker("Node-H100-01", rdma)
    d_node = DecodeWorker("Node-L40S-01")
    
    gateway = Gateway([p_node], [d_node])

    # 3. 模拟用户请求
    print(">>> 模拟开始: P/D 分离架构演示 <<<\n")
    
    user_prompt = "请帮我写一篇关于云原生架构的万字论文..." #这是一个很长的 Prompt
    gateway.handle_request(user_prompt)
