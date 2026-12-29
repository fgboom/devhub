package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var ownerPattern = regexp.MustCompile(`pid=([0-9]+),`)

func detectListeners(ctx context.Context, projects []Project) error {
	out, err := exec.CommandContext(ctx, "ss", "-Hltpn").Output()
	if err != nil {
		return err
	}
	assignPorts(projects, string(out), func(pid string) (string, error) {
		return os.Readlink(filepath.Join("/proc", pid, "cwd"))
	})
	return nil
}

// nil means unavailable. An empty slice means no visible TCP listener matched.
func assignPorts(projects []Project, output string, cwd func(string) (string, error)) {
	byPath := make(map[string]*Project)
	for i := range projects {
		projects[i].Ports = []int{}
		byPath[projects[i].Path] = &projects[i]
	}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[0] != "LISTEN" {
			continue
		}
		_, raw, err := net.SplitHostPort(fields[3])
		if err != nil {
			continue
		}
		port, err := strconv.Atoi(raw)
		if err != nil {
			continue
		}
		for _, match := range ownerPattern.FindAllStringSubmatch(line, -1) {
			dir, err := cwd(match[1])
			if err != nil {
				continue
			}
			for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
				if p := byPath[dir]; p != nil {
					if !slices.Contains(p.Ports, port) {
						p.Ports = append(p.Ports, port)
					}
					break
				}
			}
		}
	}
	for _, p := range projects {
		slices.Sort(p.Ports)
	}
}
