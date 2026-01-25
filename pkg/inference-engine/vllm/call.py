import requests
import json
import sys

def internet_dig(domain, record_type='A'):
    # 使用 Google 的公共 DNS-over-HTTPS API
    url = "https://dns.google/resolve"
    params = {
        "name": domain,
        "type": record_type
    }
    
    try:
        print(f"🌍 正在从互联网视角 Dig: {domain} ({record_type})...")
        response = requests.get(url, params=params, timeout=5)
        data = response.json()
        
        # 解析状态
        status = data.get('Status')
        if status != 0:
            print(f"❌ 解析失败或域名不存在 (Status Code: {status})")
            return

        # 打印结果
        if 'Answer' in data:
            for answer in data['Answer']:
                print(f"✅ [生效] {answer['name']} -> {answer['data']} (TTL: {answer['TTL']})")
        else:
            print("⚠️ 解析成功但没有返回 A 记录 (可能是 CNAME 链未完成或刚生效)")
            
    except Exception as e:
        print(f"🚨 请求失败 (可能是内网封锁了 dns.google): {str(e)}")

# 使用方法
if __name__ == "__main__":
    target = "mcsupply.midea.com"
    internet_dig(target)