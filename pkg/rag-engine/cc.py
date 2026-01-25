import requests
import time
from datetime import datetime

# ================= 配置区 =================
# 根据你的截图配置
PROXY_URL = "http://127.0.0.1:7890"

PROXIES = {
    "http": PROXY_URL,
    "https": PROXY_URL,
}

# Google 的网络连通性测试地址 (返回 204 No Content)
# 配合 HEAD 请求，流量几乎可以忽略不计
TARGET_URL = "https://www.google.com/generate_204"


# IP 查询地址 (返回 JSON 格式 IP)
IP_CHECK_URL = "https://api.ipify.org?format=json"

# 心跳间隔 (秒)
INTERVAL = 60 
# =========================================

def check_ip():
    try:
        response = requests.get(IP_CHECK_URL, proxies=PROXIES, timeout=10)
        if response.status_code == 200:
            return response.json().get('ip')
    except Exception:
        pass
    return "Unknown"

def keep_alive():
    try:
        # 1. 检查当前出口 IP
        current_ip = check_ip()
        
        # 2. 保持连接 (使用 HEAD 方法)
        response = requests.head(TARGET_URL, proxies=PROXIES, timeout=5)
        
        # 打印日志 (包含 IP)
        current_time = datetime.now().strftime("%H:%M:%S")
        print(f"[{current_time}] ✅ 保活成功 (状态码: {response.status_code}) | 🌐 当前出口 IP: {current_ip}")
        
    except Exception as e:
        print(f"❌ 连接失败: {e}")

if __name__ == "__main__":
    print(f"🚀 开始低流量保活 (目标: {TARGET_URL})")
    print(f"📡 代理地址: {PROXY_URL}")
    
    while True:
        keep_alive()
        time.sleep(INTERVAL)