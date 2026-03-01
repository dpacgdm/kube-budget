package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/jedib0t/go-pretty/v6/table"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Mock AWS Pricing (Hourly On-Demand)
var instancePricing = map[string]float64{
	"t3.medium":  0.0416,
	"m5.large":   0.096,
	"m5.xlarge":  0.192,
	"m5.2xlarge": 0.384,
	"c5.large":   0.085,
}

type NamespaceCost struct {
	CPUReq    float64
	MemReq    float64
	TotalCost float64
}

func main() {
	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	// 1. Connect to Kubernetes
	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		fmt.Printf("Warning: No kubeconfig found. Mocking data for demonstration.\n\n")
		printMockTable()
		os.Exit(0)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Printf("Warning: Invalid client config. Mocking data for demonstration.\n\n")
		printMockTable()
		os.Exit(0)
	}

	// 2. Fetch Nodes and build capacity map
	nodes, err := clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		// FIXED: Catch dead clusters gracefully instead of panicking!
		fmt.Printf("Warning: Could not connect to cluster API (cluster might be offline). Mocking data for demonstration.\n\n")
		printMockTable()
		os.Exit(0)
	}

	nodeCapacities := make(map[string]corev1.ResourceList)
	nodePrices := make(map[string]float64)

	for _, node := range nodes.Items {
		nodeCapacities[node.Name] = node.Status.Capacity
		
		// Fallback to m5.large if instance type label is missing
		instanceType := node.Labels["node.kubernetes.io/instance-type"]
		if price, exists := instancePricing[instanceType]; exists {
			nodePrices[node.Name] = price
		} else {
			nodePrices[node.Name] = 0.096 
		}
	}

	// 3. Fetch all Pods
	pods, err := clientset.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Printf("Warning: Could not fetch pods. Mocking data for demonstration.\n\n")
		printMockTable()
		os.Exit(0)
	}

	// 4. Calculate Costs
	costs := make(map[string]*NamespaceCost)
	hoursInMonth := 730.0

	for _, pod := range pods.Items {
		if pod.Status.Phase != corev1.PodRunning {
			continue
		}

		nodeName := pod.Spec.NodeName
		capacity, exists := nodeCapacities[nodeName]
		if !exists {
			continue
		}

		var cpuReq, memReq float64
		for _, container := range pod.Spec.Containers {
			if req, ok := container.Resources.Requests[corev1.ResourceCPU]; ok {
				cpuReq += req.AsApproximateFloat64()
			}
			if req, ok := container.Resources.Requests[corev1.ResourceMemory]; ok {
				memReq += req.AsApproximateFloat64() / (1024 * 1024 * 1024) // GiB
			}
		}

		cpuCap := capacity[corev1.ResourceCPU]
		memCap := capacity[corev1.ResourceMemory]
		nodeCPU := cpuCap.AsApproximateFloat64()
		nodeMem := memCap.AsApproximateFloat64() / (1024 * 1024 * 1024)
		hourlyRate := nodePrices[nodeName]

		// 50/50 split between CPU and Mem cost
		podCostPerHour := ((cpuReq / nodeCPU) * (hourlyRate / 2)) + ((memReq / nodeMem) * (hourlyRate / 2))
		monthlyCost := podCostPerHour * hoursInMonth

		if math.IsNaN(monthlyCost) {
			monthlyCost = 0
		}

		if _, exists := costs[pod.Namespace]; !exists {
			costs[pod.Namespace] = &NamespaceCost{}
		}

		costs[pod.Namespace].CPUReq += cpuReq
		costs[pod.Namespace].MemReq += memReq
		costs[pod.Namespace].TotalCost += monthlyCost
	}

	renderTable(costs)
}

func renderTable(costs map[string]*NamespaceCost) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Namespace", "CPU Cores Req", "Mem GiB Req", "Est. Monthly Cost ($)"})

	var total float64
	for ns, cost := range costs {
		t.AppendRow([]interface{}{ns, fmt.Sprintf("%.2f", cost.CPUReq), fmt.Sprintf("%.2f", cost.MemReq), fmt.Sprintf("$%.2f", cost.TotalCost)})
		total += cost.TotalCost
	}

	t.AppendSeparator()
	t.AppendFooter(table.Row{"CLUSTER TOTAL", "", "", fmt.Sprintf("$%.2f", total)})
	t.Render()
}

func printMockTable() {
	costs := map[string]*NamespaceCost{
		"checkout":        {CPUReq: 12.5, MemReq: 32.0, TotalCost: 2138.50},
		"search":          {CPUReq: 24.0, MemReq: 64.0, TotalCost: 3559.20},
		"recommendations": {CPUReq: 48.0, MemReq: 128.0, TotalCost: 6125.00},
		"catalog":         {CPUReq: 4.0, MemReq: 8.0, TotalCost: 879.10},
	}
	renderTable(costs)
}
