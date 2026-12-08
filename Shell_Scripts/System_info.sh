#!/bin/bash

set -euo pipefail

get_os() {
	. /etc/os-release
	echo "$PRETTY_NAME"
}

get_cpu() {
	lscpu | grep "Model name" | cut -d ":" -f 2 | xargs
}

get_ram() {
	free -h| grep "Mem:" | awk '{print $2}'
}

get_Disk_Usage() {
	df -h / | awk 'NR==2 {print $5}'
}

get_uptime () {
	uptime -p
}
echo "============ System Information ============"
echo

echo "Hostname: $(hostname)"
echo "Kernel: $(uname -r)"
echo "Operating_System: $(get_os)"
echo "CPU: $(get_cpu)"
echo "RAM: $(get_ram)"
echo "Disk Usage: $(get_Disk_Usage) used"
echo "Uptime: $(get_uptime)"

echo 
echo "============================================"

