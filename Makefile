IMAGE_NAME=mas-gpu-scheduler/mock-device-plugin:latest

.PHONY: build-plugin deploy-plugin

build-plugin:
	docker build -t $(IMAGE_NAME) -f build/mock-device-plugin/Dockerfile .

load-kind:
	kind load docker-image $(IMAGE_NAME) --name mas-gpu

deploy-plugin:
	kubectl apply -f deploy/manifests/mock-device-plugin.yaml

test-pod:
	kubectl apply -f - <<EOF
	apiVersion: v1
	kind: Pod
	metadata:
	  name: gpu-test-pod
	spec:
	  restartPolicy: OnFailure
	  containers:
	  - name: cuda-container
	    image: busybox
	    command: ["sh", "-c", "echo 'GPU Env:'; env | grep MOCK_GPU; sleep 3600"]
	    resources:
	      limits:
	        mas.com/mock-gpu: 1
	EOF

build-scheduler:
	docker build -t mas-gpu-scheduler/scheduler:latest -f build/scheduler/Dockerfile .
	kind load docker-image mas-gpu-scheduler/scheduler:latest --name mas-gpu

deploy-scheduler:
	kubectl apply -f deploy/manifests/scheduler.yaml

test-pod-scheduling:
	kubectl apply -f - <<EOF
	apiVersion: v1
	kind: Pod
	metadata:
	  name: gpu-binpack-test
	spec:
	  schedulerName: mas-scheduler
	  containers:
	  - name: cuda-container
	    image: busybox
	    command: ["sh", "-c", "sleep 3600"]
	    resources:
	      limits:
	        mas.com/mock-gpu: 1
	EOF

build-webhook:
	docker build -t mas-gpu-scheduler/webhook:latest -f build/webhook/Dockerfile .
	kind load docker-image mas-gpu-scheduler/webhook:latest --name mas-gpu

deploy-webhook:
	kubectl apply -f deploy/manifests/webhook.yaml
	./hack/deploy-webhook.sh

test-full-stack:
	kubectl apply -f - <<EOF
	apiVersion: v1
	kind: Pod
	metadata:
	  name: full-stack-gpu-pod
	spec:
	  schedulerName: mas-scheduler
	  containers:
	  - name: ai-workload
	    image: busybox
	    command: ["sh", "-c", "echo 'Training...'; sleep 3600"]
	    resources:
	      limits:
	        mas.com/mock-gpu: 2 # Should inject sidecar taking 512MB RAM
	EOF
