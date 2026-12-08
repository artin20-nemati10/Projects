#!/bin/bash

read -p "Enter Process Name: " process_name


get_cpu_usage() {
	ps -p "$pid" -o pid,comm,%cpu,%mem | awk 'NR==2 {print $3}'
}

get_ram_usage() {
	ps -p "$pid" -o pid,comm,%cpu,%mem | awk 'NR==2 {print $4}'
}

if pid=$(pgrep -x "$process_name"); then
	echo "Process is running!"
	echo "PID: $pid"
	echo "CPU Usage: $(get_cpu_usage)%"
	echo "RAM Usage: $(get_ram_usage)%"
else
	echo "Process is not running!"
fi

