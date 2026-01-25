/*
 * GPUDirect Storage (GDS) Demo - gds_loader.cu
 * 
 * [架构师批注]:
 * 这个 Demo 展示了如何把 Checkpoint 文件 (模型权重) 
 * 直接从 NVMe SSD 读进 GPU 显存 (HBM)。
 * 
 * 关键点: 这里的 "CDMA" (您可能指 DMA) 实际上是通过 cuFileReadAPI 实现的。
 * 它完全绕过了 CPU 和 Linux Page Cache (操作系统页缓存)。
 * 
 * 编译命令: nvcc -o gds_loader gds_loader.cu -lcufile
 */

#include <fcntl.h>
#include <unistd.h>
#include <cuda_runtime.h>
#include <cufile.h>
#include <iostream>

#define CHECK_CUDA(call) \
    { \
        cudaError_t err = call; \
        if (err != cudaSuccess) { \
            std::cerr << "CUDA Error: " << cudaGetErrorString(err) << std::endl; \
            exit(1); \
        } \
    }

#define CHECK_CUFILE(call) \
    { \
        CUfileError_t err = call; \
        if (err.err != CU_FILE_SUCCESS) { \
            std::cerr << "cuFile Error: " << cufileop_status_error(err) << std::endl; \
            exit(1); \
        } \
    }

int main(int argc, char *argv[]) {
    if (argc < 2) {
        std::cerr << "Usage: ./gds_loader <path_to_checkpoint_file>" << std::endl;
        return 1;
    }
    
    const char *filepath = argv[1];
    size_t size = 1024 * 1024 * 1024; // 假设我们要读 1GB 的 chunks
    
    // 1. 初始化 cuFile 驱动 (GDS Driver)
    CHECK_CUFILE(cuFileDriverOpen());
    std::cout << "[GDS] cuFile Driver Initialized." << std::endl;

    // 2. 申请 GPU 显存
    void *d_buffer;
    CHECK_CUDA(cudaMalloc(&d_buffer, size));
    std::cout << "[GDS] Allocated 1GB GPU Buffer at " << d_buffer << std::endl;

    // 3. 注册显存给 GDS (Pin Memory)
    // [关键]: 这一步告诉网卡/SSD 控制器："这块显存我已经锁定了，你可以直接往里写，放心不会跑。"
    // 这是 DMA (直接内存访问) 的前提。
    CUfileError_t registerErr = cuFileBufRegister(d_buffer, size, 0);
    if (registerErr.err != CU_FILE_SUCCESS) {
         std::cerr << "Warning: Failed to register buffer (Fallback to compatibility mode?)" << std::endl;
    }

    // 4. 打开文件 (O_DIRECT 是必须的)
    // O_DIRECT: 告诉操作系统 "别管闲事"，不要把文件缓存在 RAM 里，直接让我操作磁盘 IO。
    int fd = open(filepath, O_RDONLY | O_DIRECT);
    if (fd < 0) {
        std::cerr << "Failed to open file: " << filepath << std::endl;
        return 1;
    }

    // 5. 创建 GDS 句柄
    CUfileHandle_t fh;
    CUfileDescr_t descr;
    memset(&descr, 0, sizeof(CUfileDescr_t));
    descr.handle.fd = fd;
    descr.type = CU_FILE_HANDLE_TYPE_OPAQUE_FD;
    CHECK_CUFILE(cuFileHandleRegister(&fh, &descr));

    // 6. [核心动作]: 直接读取 (READ: NVMe -> GPU) 
    // 这里发生了您说的 "CDMA" (DMA / Direct Memory Access)。
    // 数据流向: NVMe SSD -> PCIe Bus -> GPU HBM
    // CPU 仅仅是发了个命令，整个搬运过程 CPU 占用率接近 0%。
    std::cout << "[GDS] Starting Direct Read..." << std::endl;
    ssize_t ret = cuFileRead(fh, d_buffer, size, 0, 0);
    
    if (ret < 0) {
         std::cerr << "Read failed" << std::endl;
    } else {
         std::cout << "[GDS] Successfully transferred " << ret << " bytes directly to HBM!" << std::endl;
    }

    // Cleanup
    cuFileHandleDeregister(fh);
    close(fd);
    cuFileBufDeregister(d_buffer);
    cudaFree(d_buffer);
    cuFileDriverClose();
    
    return 0;
}
