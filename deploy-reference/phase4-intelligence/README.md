# Phase 4: Intelligence (Agentic Ops) (智能运维)

This phase deploys the "Brain" of the scheduler: an autonomous agent that monitors global state and performs active remediation.
本阶段部署调度器的“大脑”：一个自主 Agent，负责监控全局状态并执行主动修复。

## Components (组件)

### 1. DCGM Exporter (GPU 监控导出器)

Exports detailed GPU telemetry (Ecc, Temperature, SmClock, Memory, Util) to Prometheus.
将详细的 GPU 遥测数据（ECC 错误、温度、频率、显存、利用率）导出到 Prometheus。

### 2. Ops Agent (Skeleton) (运维 Agent 骨架)

A Python-based control loop that implements the **Observe-Act-Evolve** cycle.
一个基于 Python 的控制循环，实现了 **观察-行动-进化** 的闭环逻辑。

- **Observe**: Polling Prometheus for `dcgm_gpu_utilization`.
  **观察**: 轮询 Prometheus 获取 `dcgm_gpu_utilization` 指标。
- **Act**: Detecting "Zombie Pods" (0% util for long time) and simulating intervention.
  **行动**: 检测“僵尸 Pod”（长时间 0% 利用率）并模拟干预措施。

## Installation (安装)

1. **Install Monitoring (DCGM) (安装监控)**

   ```bash
   ./install_dcgm.sh
   ```

2. **Run Agent (Local Mode) (运行 Agent - 本地模式)**

   ```bash
   cd agent
   # pip install -r requirements.txt
   python main.py
   ```
