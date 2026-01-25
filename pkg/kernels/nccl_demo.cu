#include <stdio.h>
#include "cuda_runtime.h"
#include "nccl.h"

// [架构师批注]:
// 这段代码展示了 NCCL 的 "硬件无关性 (Primitive Agnostic)"。
// 无论是走 NVLink (机内高速互联) 还是 InfiniBand/RoCE (机间网络)，
// 上层 API 是完全一样的：都是调用 `ncclAllReduce`。
// 具体的物理路径走哪里，完全由 NCCL 库和显卡驱动在运行时自动探测决定。

#define CUDACHECK(cmd) do {                         \
  cudaError_t e = cmd;                              \
  if( e != cudaSuccess ) {                          \
    printf("Failed: Cuda error %s:%d '%s'\n",       \
        __FILE__,__LINE__,cudaGetErrorString(e));   \
    exit(EXIT_FAILURE);                             \
  }                                                 \
} while(0)

#define NCCLCHECK(cmd) do {                         \
  ncclResult_t r = cmd;                             \
  if (r!= ncclSuccess) {                            \
    printf("Failed: NCCL error %s:%d '%s'\n",       \
        __FILE__,__LINE__,ncclGetErrorString(r));   \
    exit(EXIT_FAILURE);                             \
  }                                                 \
} while(0)

int main(int argc, char* argv[]) {
  // 1. 模拟 2 张显卡 (TP=2 的最简场景)
  int nDev = 2;
  int size = 32*1024*1024; // 32MB 的数据载荷 (Payload)
  int *devs = new int[nDev];
  
  // 2. 通信域初始化 (Comms Management)
  // 建立一个 "通信环 (Ring)" 或者 "树 (Tree)"。
  // 在这一步，NCCL 会探测你是 NVLink 还是 PCIe。
  ncclComm_t* comms = new ncclComm_t[nDev];
  NCCLCHECK(ncclCommInitAll(comms, nDev, devs));

  // 3. 在每张 GPU 上申请显存
  float** sendbuff = (float**)malloc(nDev * sizeof(float*));
  float** recvbuff = (float**)malloc(nDev * sizeof(float*));
  cudaStream_t* s = (cudaStream_t*)malloc(nDev * sizeof(cudaStream_t));

  for (int i = 0; i < nDev; ++i) {
    CUDACHECK(cudaSetDevice(i));
    CUDACHECK(cudaMalloc(sendbuff + i, size * sizeof(float)));
    CUDACHECK(cudaMalloc(recvbuff + i, size * sizeof(float)));
    CUDACHECK(cudaStreamCreate(s + i));
  }

  // 4. 集合通信操作: AllReduce (最重要的算子)
  // 语义："所有人都把自己手中的 `sendbuff` 拿出来，累加(Sum)之后，
  //       把最终的总和结果填回到每个人手中的 `recvbuff` 里。"
  // ----------------------------------------------------------------
  // [物理路径]:
  // - 如果这2张卡有 NVLink: 数据直接通过光速通道传输。
  // - 如果没有: 数据通过 PCIe 走到 CPU 内存中转 (慢)。
  // ----------------------------------------------------------------
  printf("Starting Warmup AllReduce...\n");
  for (int i = 0; i < nDev; ++i) {
    CUDACHECK(cudaSetDevice(i));
    // 异步启动: CPU 发完指令就走了，GPU 自己会在后台慢慢传
    NCCLCHECK(ncclAllReduce((const void*)sendbuff[i], (void*)recvbuff[i], size, ncclFloat, ncclSum,
        comms[i], s[i]));
  }
  
  // 5. 同步 (Sync)
  // 等待 GPU 干完活
  for (int i = 0; i < nDev; ++i) {
    CUDACHECK(cudaSetDevice(i));
    CUDACHECK(cudaStreamSynchronize(s[i]));
  }
  
  printf("AllReduce Completed. Data is synchronized across GPUs.\n");

  // Cleanup...
  return 0;
}
