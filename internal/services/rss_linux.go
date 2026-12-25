//go:build linux

package services

import (
	"fmt"
	"os"
	"strconv"
)

// ProcessRSSKB reads VmRSS from procfs for pid.
func ProcessRSSKB(pid int) (int64, bool) {
	if pid <= 0 {
		return 0, false
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, false
	}
	return parseVmRSSKB(string(data))
}

// ProcessTreeRSSKB sums VmRSS in KiB across rootPID and all descendant
// processes (such as WebKitWebProcess, WebKitNetworkProcess, and
// WebKitGPUProcess children on Linux).
func ProcessTreeRSSKB(rootPID int) (int64, bool) {
	if rootPID <= 0 {
		return 0, false
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	procs := make(map[int]procStatus, 64)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			continue
		}
		if st, ok := parseProcStatus(string(data)); ok {
			procs[pid] = st
		}
	}
	return sumProcessTreeRSSKB(rootPID, procs)
}
