import sglang as sgl

# 架构师注：
# SGLang 在 vLLM 不擅长的领域表现出色：复杂、结构化、多轮交互。
# RadixAttention 构建了 KV Cache 的 Trie（前缀树）。

@sgl.function
def multi_turn_chat(s, topic):
    # 1. 系统提示词（共享前缀）
    # 这部分只计算一次，并存储在 Radix Tree 的根节点中。
    # 所有后续请求都将复用此 KV Cache 块。
    s += "You are a knowledgeable AI Infrastructure Architect. Answer concisely."
    
    # 2. 用户第一轮对话
    s += "User: Tell me about " + topic + "\n"
    s += "Assistant:" + sgl.gen("answer_1", max_tokens=64)
    
    # 3. 用户第二轮对话（上下文复用）
    # SGLang 会自动找到上述前缀的 KV Cache 并追加内容。
    s += "User: Can you elaborate on the hardware requirements?\n"
    s += "Assistant:" + sgl.gen("answer_2", max_tokens=128)

def run_sglang_worker():
    # 运行时配置了 FlashInfer（比 FlashAttn 更快）
    # disable_radix_cache=False 是默认值，启用了基于树的复用。
    runtime = sgl.Runtime(model_path="meta-llama/Llama-2-7b-chat-hf",
                          mem_fraction_static=0.8) # 预留 80% 用于缓存
    
    sgl.set_default_backend(runtime)

    # 运行共享相同前缀结构的批处理请求
    topics = ["InfiniBand", "NVLink", "HBM3e"]
    
    states = [multi_turn_chat.run(topic=t) for t in topics]
    
    for state in states:
        print(state["answer_1"])

if __name__ == "__main__":
    run_sglang_worker()
