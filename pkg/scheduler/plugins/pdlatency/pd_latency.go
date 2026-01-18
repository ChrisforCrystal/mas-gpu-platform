package pdlatency

import (
	"context"
	"fmt"
	"math"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/kubernetes/pkg/scheduler/framework"
)

// PDLatency is a Score plugin that favors nodes close to existing Prefill pods.
// Name is the name of the plugin used in the plugin registry and configurations.
const Name = "PDLatency"

// PDLatency is the plugin structure
type PDLatency struct {
	handle framework.Handle
}

var _ framework.ScorePlugin = &PDLatency{}

// New initializes a new plugin and returns it.
func New(_ runtime.Object, h framework.Handle) (framework.Plugin, error) {
	return &PDLatency{handle: h}, nil
}

// Name returns name of the plugin. It is used in logs, etc.
func (pl *PDLatency) Name() string {
	return Name
}

// Score invoked at the score extension point.
// Logic: If the incoming pod is a "Decode" pod, find its partner "Prefill" pods using 'mas.com/job-id'.
// Give higher scores to nodes that are topologically closer to the Prefill pods.
// [中文详解] Score 评分扩展点
// 这是调度器的核心逻辑。它的目标是：如果当前调度的是一个 Decode Pod，
// 我们要竭尽全力把它安排在离 Prefill Pod 最近的地方。
func (pl *PDLatency) Score(ctx context.Context, state *framework.CycleState, pod *v1.Pod, nodeName string) (int64, *framework.Status) {
	// 1. Identity Check: Only care about Decode pods (身份检查)
	// 如果不是 Decode 任务，我们不关心，直接给 0 分（让其他插件去打分）
	// (Assumes pods have label: mas.com/role=decode)
	if pod.Labels["mas.com/role"] != "decode" {
		return 0, nil
	}

	jobID := pod.Labels["mas.com/job-id"]
	if jobID == "" {
		return 0, nil // No Job ID, cannot pair. (没有 Job ID 没法配对)
	}

	// 2. Get Node Info (获取当前正在打分的节点信息)
	nodeInfo, err := pl.handle.SnapshotSharedLister().NodeInfos().Get(nodeName)
	if err != nil || nodeInfo.Node() == nil {
		return 0, framework.NewStatus(framework.Error, fmt.Sprintf("getting node %q from Snapshot: %v", nodeName, err))
	}
	targetNode := nodeInfo.Node()

	// 3. Find "Partner" Pods (寻找"搭档")
	// 我们需要找到同一个 Job ID 下的 Prefill Pod 都在哪里。
	// In a real implementation, we would use an Indexer for speed. Here we iterate all pods (slow but clear).
	allPods, _ := pl.handle.SnapshotSharedLister().Pods().List(nil)
	
	var maxScore int64 = 0

	for _, p := range allPods {
		// Filter for Partner: Same Job ID + Role is Prefill
		if p.Labels["mas.com/job-id"] == jobID && p.Labels["mas.com/role"] == "prefill" && p.Spec.NodeName != "" {
			
			// Get Partner's Node
			pNodeInfo, err := pl.handle.SnapshotSharedLister().NodeInfos().Get(p.Spec.NodeName)
			if err != nil || pNodeInfo.Node() == nil {
				continue 
			}
			pNode := pNodeInfo.Node()

			// 4. Calculate Topological Distance (计算拓扑距离)
			// 看这个 Prefill 节点和当前 Target 节点有多近
			score := calculateDistanceScore(targetNode, pNode)
			if score > maxScore {
				maxScore = score
			}
		}
	}

	return maxScore, nil
}

// ScoreExtensions of the Score plugin.
func (pl *PDLatency) ScoreExtensions() framework.ScoreExtensions {
	return pl
}

// NormalizeScore normalizes the score for all nodes.
// [中文详解] 归一化分数
// 将原始分数映射到 [0, 100] 的标准区间，这是 K8s 调度框架的要求。
func (pl *PDLatency) NormalizeScore(ctx context.Context, state *framework.CycleState, p *v1.Pod, scores framework.NodeScoreList) *framework.Status {
	// Simple normalization: map 0-100 linear
	var max int64 = 0
	for _, score := range scores {
		if score.Score > max {
			max = score.Score
		}
	}

	if max == 0 {
		return nil
	}

	for i := range scores {
		scores[i].Score = int64(math.Round(float64(scores[i].Score) / float64(max) * float64(framework.MaxNodeScore)))
	}
	return nil
}

// calculateDistanceScore determines the score based on topological proximity.
// [中文详解] 距离打分算法 (核心中的核心)
// 根据物理拓扑亲和性打分。分越高，传输 KV Cache 越快。
func calculateDistanceScore(nodeA, nodeB *v1.Node) int64 {
	// A. Same Node (Zero Copy / Local Memory) -> Best!
	// 就在同一台机器上！可以直接利用 PCIe P2P 或者共享内存，零拷贝。
	if nodeA.Name == nodeB.Name {
		return 100
	}

	// B. Same Rack (Tor Switch) -> Good (Low Latency)
	// 在同一个机柜（如 label: rack=rack-01）。
	// 数据只需要经过顶柜交换机 (ToR Switch)，延迟极低 (微秒级)。
	// Assumes node label: topology.kubernetes.io/rack
	if nodeA.Labels["topology.kubernetes.io/rack"] != "" && 
	   nodeA.Labels["topology.kubernetes.io/rack"] == nodeB.Labels["topology.kubernetes.io/rack"] {
		return 80
	}

	// C. Same Zone (Data Center) -> Okay
	// 在同一个数据中心/可用区（如 zone=us-west-1a）。
	// 数据可能要跨核心层交换机，会有毫秒级延迟，但在可接受范围内。
	// Assumes node label: topology.kubernetes.io/zone
	if nodeA.Labels["topology.kubernetes.io/zone"] != "" && 
	   nodeA.Labels["topology.kubernetes.io/zone"] == nodeB.Labels["topology.kubernetes.io/zone"] {
		return 50
	}

	// D. Different Zone -> Bad (High Latency)
	// 跨机房了。光速物理延迟没法救。别选这个。
	return 0
}
