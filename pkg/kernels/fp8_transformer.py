import torch
import transformer_engine.pytorch as te
from transformer_engine.common import recipe

def demonstrate_fp8_training():
    """
    Shows how H100 FP8 Tensor Cores are used via Transformer Engine.
    """
    if not torch.cuda.is_available():
        print("CUDA not available, skipping.")
        return

    # 1. Define Layer (TE Linear supports FP8 auto-casting)
    # Replaces torch.nn.Linear
    layer = te.Linear(in_features=768, out_features=768, bias=True).cuda()
    
    # 2. Input Data (BF16 input)
    x = torch.randn(16, 128, 768).cuda().bfloat16()
    
    # 3. Create FP8 Recipe (Delayed Scaling)
    fp8_recipe = recipe.DelayedScaling(
        margin=0, 
        interval=1,
        fp8_format=recipe.Format.E4M3
    )

    print("\n[Transformer Engine] Starting FP8 Forward Pass...")
    
    # 4. Context Manager enables FP8 execution
    # On H100, this will use FP8 Tensor Cores. 
    # On A100, it falls back to BF16/FP16.
    with te.fp8_autocast(enabled=True, fp8_recipe=fp8_recipe):
        y = layer(x)
    
    print(f"[Transformer Engine] Output shape: {y.shape}")
    print("[Transformer Engine] Backward pass will also be in FP8.")
    
    loss = y.mean()
    loss.backward()
    print("[Transformer Engine] Gradients calculated.")

if __name__ == "__main__":
    demonstrate_fp8_training()
