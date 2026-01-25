import subprocess
import sys
import re

def get_gpu_topology():
    """
    解析 'nvidia-smi topo -m' 命令的输出，理解 GPU 之间的物理连接方式。
    返回 GPU 连接性矩阵/图。
    """
    try:
        output = subprocess.check_output(["nvidia-smi", "topo", "-m"], encoding='utf-8')
    except Exception as e:
        print(f"执行 nvidia-smi 失败: {e}")
        return None

    lines = output.strip().split('\n')
    # 简化的解析逻辑
    print("正在分析 GPU 物理拓扑...")
    
    nvlink_count = 0
    sys_count = 0
    
    for line in lines:
        if "NV" in line:
            nvlink_count += line.count("NV")
        if "SYS" in line:
            sys_count += line.count("SYS")
            
    return {
        "raw_output": output,
        "nvlink_links": nvlink_count,
        "sys_links": sys_count
    }

def audit_node_capability():
    """
    智能判断：这台节点到底适合干什么？
    - 是适合做重型训练 (TP 密集型)？
    - 还是只适合做推理/数据处理 (DP 密集型)？
    """
    topo = get_gpu_topology()
    if not topo:
        print("未检测到 GPU 拓扑数据。")
        return

    print(topo["raw_output"])
    
    # 启发式判断逻辑:
    # 如果输出里含有很多 "NV" 字样，说明有很多 NVLink 连接 (如 HGX/DGX)。
    if topo["nvlink_links"] > 10:
        print("\n[鉴定结论]: ✅ 高性能训练节点 (HGX/DGX)")
        print("   - 检测到高带宽 NVLink 互联。")
        print("   - 推荐用途: Tensor Parallel (Megatron-LM), 重型全量微调。")
    elif topo["sys_links"] > 0:
        print("\n[鉴定结论]: ⚠️  PCIe / 推理节点 (普通服务器)")
        print("   - GPU 之间通过 PCIe/系统内存 (SYS) 连接，速度较慢。")
        print("   - 不推荐: 跑 TP (张量并行) 会非常慢。")
        print("   - 推荐用途: Data Parallel, 推理服务 (vLLM/SGLang), 单卡任务。")

if __name__ == "__main__":
    audit_node_capability()
