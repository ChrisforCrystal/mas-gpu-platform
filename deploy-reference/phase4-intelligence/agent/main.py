import time
import os
import logging

# Placeholder for PromQL client
# from prometheus_api_client import PrometheusConnect

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("GPUAgent")


from kubernetes import client, config

def observe_cluster():
    """
    Step 1: Observe
    Query Prometheus for GPU Metrics. For Demo, we fetch simulating mock data.
    """
    logger.info("Observing GPU metrics...")
    # Simulation: Node 1 is idle (Low Load), Node 2 is busy (High Load)
    return {
        "kind-worker": "low",    # Simulating low usage
        "kind-worker2": "high"   # Simulating high usage
    }

def update_node_labels(metrics):
    """
    Step 2: Act (Feedback to Scheduler)
    Patch Node Labels so Scheduler can see real load.
    """
    try:
        config.load_kube_config() # Or load_incluster_config
        v1 = client.CoreV1Api()
        
        for node, load in metrics.items():
            label_value = load  # low, medium, high
            logger.info(f"Patching Node {node} with mas.com/gpu-load={label_value}")
            
            # Patch the node
            body = {
                "metadata": {
                    "labels": {
                        "mas.com/gpu-load": label_value
                    }
                }
            }
            # We use ignore check for demo if node doesn't exist
            try:
                v1.patch_node(node, body)
            except Exception as e:
                logger.warning(f"Failed to patch {node}: {e}")

    except Exception as e:
        logger.error(f"K8s Client Error: {e}")

def run_loop():
    logger.info("Starting AI Platform Agent Loop (Load Reporter)...")
    while True:
        try:
            metrics = observe_cluster()
            update_node_labels(metrics)
            
            # analyze_and_plan(metrics) # Old logic kept for reference
        except Exception as e:
            logger.error(f"Error in loop: {e}")
        
        time.sleep(30)

if __name__ == "__main__":
    run_loop()
