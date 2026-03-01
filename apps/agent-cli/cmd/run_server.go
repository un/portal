package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func runServerHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.InitError != nil {
		return newCommandError("initialize dependencies", ExitCodePreflight, deps.InitError)
	}
	if deps.CredentialStore == nil {
		return newCommandError("credential storage is not configured", ExitCodePreflight, nil)
	}
	if deps.ServerRuntime == nil {
		return newCommandError("server runtime is not configured", ExitCodePreflight, nil)
	}

	fs := flag.NewFlagSet("run-server", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Validate startup prerequisites and exit")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	identity, err := enroll.LoadIdentity(ctx, deps.CredentialStore)
	if err != nil {
		return newCommandError("load enrolled node identity", ExitCodeAuth, err)
	}

	if identity.NodeID == "" || identity.OrgID == "" || identity.NetworkID == "" {
		return newCommandError("node identity is incomplete; rerun enroll", ExitCodePreflight, nil)
	}

	backendHealth, err := probeBackend(ctx, deps)
	if err != nil {
		return newCommandError("control backend preflight failed", ExitCodePreflight, err)
	}

	if runtimeDeps, ok := deps.ServerRuntime.(*runtimepkg.ServerRuntime); ok {
		if err := configureServerDiscovery(runtimeDeps, deps, identity); err != nil {
			return newCommandError("configure server discovery", ExitCodePreflight, err)
		}
	}

	if *dryRun {
		_, _ = fmt.Fprintf(stdout, "Server runtime dry-run successful for node=%s backendHealthy=%t\n", identity.NodeID, backendHealth.Healthy)
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Server runtime starting for node=%s\n", identity.NodeID)
	return deps.ServerRuntime.Run(ctx, identity)
}

func configureServerDiscovery(runtimeDeps *runtimepkg.ServerRuntime, deps Deps, identity enroll.NodeIdentity) error {
	if runtimeDeps == nil || deps.ControlBackend == nil {
		return nil
	}

	ports, err := runtimepkg.ParsePortList(os.Getenv("AGENT_DISCOVERY_PORTS"))
	if err != nil {
		return err
	}
	if len(ports) == 0 {
		runtimeDeps.Discovery = nil
		return nil
	}

	publisher := runtimepkg.NewBackendPortPublisher(deps.ControlBackend, identity)
	filteredPublisher := runtimepkg.ServerPortPublisher(publisher)

	networkAllowlist, err := runtimepkg.ParsePortList(os.Getenv("AGENT_DISCOVERY_ALLOWLIST_PORTS"))
	if err != nil {
		return err
	}
	nodeAllowlist, err := runtimepkg.ParsePortList(os.Getenv("AGENT_DISCOVERY_NODE_ALLOWLIST_PORTS"))
	if err != nil {
		return err
	}
	if len(networkAllowlist) > 0 || len(nodeAllowlist) > 0 {
		filteredPublisher = &runtimepkg.AllowlistFilteringPublisher{
			Allowlist: runtimepkg.PortAllowlist{NetworkPorts: networkAllowlist, NodePorts: nodeAllowlist},
			Next:      filteredPublisher,
		}
	}

	discovery := runtimepkg.NewServerPortDiscovery(&runtimepkg.ConfiguredPortScanner{Ports: ports}, filteredPublisher)
	if raw := strings.TrimSpace(os.Getenv("AGENT_DISCOVERY_POLL_INTERVAL")); raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("AGENT_DISCOVERY_POLL_INTERVAL: %w", err)
		}
		discovery.PollInterval = interval
	}
	if raw := strings.TrimSpace(os.Getenv("AGENT_DISCOVERY_DEBOUNCE")); raw != "" {
		window, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("AGENT_DISCOVERY_DEBOUNCE: %w", err)
		}
		discovery.DebounceWindow = window
	}

	runtimeDeps.Discovery = discovery

	leaseTTLSeconds := int64(30)
	if raw := strings.TrimSpace(os.Getenv("AGENT_LEASE_TTL_SECONDS")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("AGENT_LEASE_TTL_SECONDS must be a positive integer")
		}
		leaseTTLSeconds = parsed
	}

	if leaseManager, ok := deps.ControlBackend.(controlbackend.LeaseManager); ok {
		scheduler := runtimepkg.NewLeaseRenewScheduler(leaseManager, func() []controlbackend.LeaseRenewal {
			return publisher.LeaseRenewals(leaseTTLSeconds)
		})
		if raw := strings.TrimSpace(os.Getenv("AGENT_LEASE_RENEW_INTERVAL")); raw != "" {
			interval, err := time.ParseDuration(raw)
			if err != nil {
				return fmt.Errorf("AGENT_LEASE_RENEW_INTERVAL: %w", err)
			}
			scheduler.Interval = interval
		}
		if raw := strings.TrimSpace(os.Getenv("AGENT_LEASE_RENEW_BACKOFF")); raw != "" {
			backoff, err := time.ParseDuration(raw)
			if err != nil {
				return fmt.Errorf("AGENT_LEASE_RENEW_BACKOFF: %w", err)
			}
			scheduler.RetryBackoff = backoff
		}
		if raw := strings.TrimSpace(os.Getenv("AGENT_LEASE_RENEW_MAX_ATTEMPTS")); raw != "" {
			attempts, err := strconv.Atoi(raw)
			if err != nil || attempts <= 0 {
				return fmt.Errorf("AGENT_LEASE_RENEW_MAX_ATTEMPTS must be a positive integer")
			}
			scheduler.MaxAttempts = attempts
		}
		if raw := strings.TrimSpace(os.Getenv("AGENT_LEASE_RENEW_JITTER")); raw != "" {
			jitter, err := strconv.ParseFloat(raw, 64)
			if err != nil || jitter < 0 || jitter > 1 {
				return fmt.Errorf("AGENT_LEASE_RENEW_JITTER must be between 0 and 1")
			}
			scheduler.Jitter = jitter
		}
		runtimeDeps.LeaseScheduler = scheduler
	}

	return nil
}
