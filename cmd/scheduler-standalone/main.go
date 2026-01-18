package main

import (
	"os"

	"mas-gpu-scheduler/pkg/scheduler/plugins/pdlatency"

	"k8s.io/kubernetes/cmd/kube-scheduler/app"
)

// ... (keep existing code) ...

func main() {
	// ... (keep comments) ...
    
    command := app.NewSchedulerCommand(
        // Register our new PDLatency plugin
        app.WithPlugin(pdlatency.Name, pdlatency.New),
        // app.WithPlugin(Name, NewPlugin), // <--- GPUBinPacking (disabled)
    )

    if err := command.Execute(); err != nil {
        os.Exit(1)
    }
}
