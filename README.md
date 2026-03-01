# kube-budget

A Go CLI tool that calculates Kubernetes costs at the namespace and pod level based on **Resource Requests**. 

Unlike AWS Cost Explorer, `kube-budget` maps EC2 instance pricing directly to the workloads consuming the capacity, giving platform teams accurate, actionable FinOps data.

## Features
- **Request-Based Billing:** Charges teams for resources they reserve, incentivizing right-sizing.
- **Namespace Grouping:** Outputs an ASCII table of costs per namespace.
- **CI/CD Ready:** Designed to be run as a CronJob or GitHub Action to post daily Slack alerts.

## Quick Start

```sh
# Build
go build -o kube-budget main.go

# Run against your current KUBECONFIG
./kube-budget

Example Output

+-----------------+---------------+-------------+-----------------------+
| Namespace       | CPU Cores Req | Mem GiB Req | Est. Monthly Cost ($) |
+-----------------+---------------+-------------+-----------------------+
| checkout        | 12.50         | 32.00       | $2138.50              |
| search          | 24.00         | 64.00       | $3559.20              |
| recommendations | 48.00         | 128.00      | $6125.00              |
| catalog         | 4.00          | 8.00        | $879.10               |
+-----------------+---------------+-------------+-----------------------+
| CLUSTER TOTAL   |               |             | $12701.80             |
+-----------------+---------------+-------------+-----------------------+
