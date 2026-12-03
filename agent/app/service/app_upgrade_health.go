package service

// fork: unattended upgrades are only kept when the new containers stay up.

import (
	"context"
	"fmt"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/app/task"
	"github.com/1Panel-dev/1Panel/agent/utils/docker"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
)

const (
	upgradeStableWindow    = time.Minute
	upgradeStableDeadline  = 5 * time.Minute
	upgradeStableInterval  = 5 * time.Second
	upgradeStableRestarts  = 3
	upgradeRestartPolicyNo = "no"
)

type upgradeContainerState struct {
	ID            string
	Service       string
	Status        string
	Health        string
	ExitCode      int
	RestartCount  int
	RestartPolicy string
}

// upgradeStabilityTracker decides from successive container snapshots whether an upgrade holds.
type upgradeStabilityTracker struct {
	expected    []string
	started     time.Time
	stableSince time.Time
	restarts    map[string]int
}

func newUpgradeStabilityTracker(expected []string, now time.Time) *upgradeStabilityTracker {
	return &upgradeStabilityTracker{expected: expected, started: now, restarts: map[string]int{}}
}

// observe returns done once the services stayed up for the whole window, and an error as soon
// as they cannot be expected to.
func (s *upgradeStabilityTracker) observe(now time.Time, states []upgradeContainerState) (bool, error) {
	pending := ""
	seen := make(map[string]bool, len(states))
	for _, state := range states {
		seen[state.Service] = true
		key := state.Service + "/" + state.ID // a service may run several containers
		restarts, known := s.restarts[key]
		s.restarts[key] = state.RestartCount
		finished := state.Status == "exited" && state.ExitCode == 0 &&
			(state.RestartPolicy == "" || state.RestartPolicy == upgradeRestartPolicyNo)
		switch {
		case state.Status == "dead":
			return false, fmt.Errorf("service %s is dead", state.Service)
		case state.Status == "exited" && state.ExitCode != 0 &&
			(state.RestartPolicy == "" || state.RestartPolicy == upgradeRestartPolicyNo):
			return false, fmt.Errorf("service %s exited with code %d", state.Service, state.ExitCode)
		case state.RestartCount >= upgradeStableRestarts:
			return false, fmt.Errorf("service %s keeps restarting (%d times)", state.Service, state.RestartCount)
		case state.Health == "unhealthy":
			return false, fmt.Errorf("service %s is unhealthy", state.Service)
		case finished:
		case state.Status != "running":
			pending = fmt.Sprintf("service %s is %s", state.Service, state.Status)
		case state.Health == "starting":
			pending = fmt.Sprintf("service %s health check is still starting", state.Service)
		case known && state.RestartCount != restarts:
			pending = fmt.Sprintf("service %s restarted", state.Service)
		}
	}
	for _, name := range s.expected {
		if !seen[name] {
			pending = fmt.Sprintf("service %s has no container", name)
		}
	}
	if len(states) == 0 {
		pending = "no containers found"
	}

	if pending != "" {
		s.stableSince = time.Time{}
	} else {
		if s.stableSince.IsZero() {
			s.stableSince = now
		}
		if now.Sub(s.stableSince) >= upgradeStableWindow {
			return true, nil
		}
	}
	if now.Sub(s.started) >= upgradeStableDeadline {
		if pending == "" {
			pending = "containers did not stay up long enough"
		}
		return false, fmt.Errorf("upgraded application is not stable: %s", pending)
	}
	return false, nil
}

func waitUpgradeStable(t *task.Task, install model.AppInstall, envContent []byte) error {
	project, err := docker.GetComposeProject(install.Name, install.GetPath(), []byte(install.DockerCompose), envContent, false)
	if err != nil {
		return err
	}
	var expected []string
	for _, service := range project.Services {
		if !skipCheckStatus(service) {
			expected = append(expected, service.Name)
		}
	}
	if len(expected) == 0 {
		return nil
	}
	ctx := t.TaskCtx
	if ctx == nil {
		ctx = context.Background()
	}
	logStr := "Check that the upgraded containers stay running"
	t.LogStart(logStr)
	tracker := newUpgradeStabilityTracker(expected, time.Now())
	ticker := time.NewTicker(upgradeStableInterval)
	defer ticker.Stop()
	for {
		states, listErr := loadUpgradeContainerStates(ctx, install.GetPath(), expected)
		if listErr != nil {
			t.Logf("WARNING: inspect upgraded containers failed: %v", listErr)
		}
		done, err := tracker.observe(time.Now(), states)
		if err != nil {
			t.LogFailedWithErr(logStr, err)
			return err
		}
		if done {
			t.LogSuccess(logStr)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func loadUpgradeContainerStates(ctx context.Context, installPath string, expected []string) ([]upgradeContainerState, error) {
	client, err := docker.NewDockerClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	containers, err := client.ContainerList(ctx, container.ListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.Arg("label", composeWorkdirLabel+"="+installPath)),
	})
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]bool, len(expected))
	for _, name := range expected {
		wanted[name] = true
	}
	states := make([]upgradeContainerState, 0, len(containers))
	for _, item := range containers {
		service := item.Labels[composeServiceLabel]
		if !wanted[service] {
			continue
		}
		info, err := client.ContainerInspect(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		if info.ContainerJSONBase == nil || info.State == nil {
			return nil, fmt.Errorf("container state of service %s is not available", service)
		}
		state := upgradeContainerState{
			ID:           item.ID,
			Service:      service,
			Status:       info.State.Status,
			ExitCode:     info.State.ExitCode,
			RestartCount: info.RestartCount,
		}
		if info.State.Health != nil {
			state.Health = info.State.Health.Status
		}
		if info.HostConfig != nil {
			state.RestartPolicy = string(info.HostConfig.RestartPolicy.Name)
		}
		states = append(states, state)
	}
	return states, nil
}
