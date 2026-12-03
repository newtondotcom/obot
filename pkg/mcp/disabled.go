package mcp

import (
	"context"
	"fmt"
	"io"

	"github.com/obot-platform/obot/apiclient/types"
)

// disabledBackend proxies remote and vMCP servers only. It does not start Docker
// or Kubernetes workloads, so Obot can run without a container runtime.
type disabledBackend struct{}

func newDisabledBackend() backend {
	return &disabledBackend{}
}

func (d *disabledBackend) ensureServerDeployment(_ context.Context, server ServerConfig) (ServerConfig, error) {
	if err := d.requireRemoteOrVMCP(server.Runtime); err != nil {
		return ServerConfig{}, err
	}
	return server, nil
}

func (d *disabledBackend) deployServer(_ context.Context, server ServerConfig) error {
	return d.requireRemoteOrVMCP(server.Runtime)
}

func (d *disabledBackend) streamServerLogs(context.Context, string) (io.ReadCloser, error) {
	return nil, &ErrNotSupportedByBackend{Feature: "server logs", Backend: RuntimeBackendDisabled}
}

func (d *disabledBackend) getServerDetails(context.Context, string) (types.MCPServerDetails, error) {
	return types.MCPServerDetails{}, ErrServerNotRunning
}

func (d *disabledBackend) restartServer(_ context.Context, server ServerConfig) error {
	if err := d.requireRemoteOrVMCP(server.Runtime); err != nil {
		return err
	}
	return &ErrNotSupportedByBackend{Feature: "restart", Backend: RuntimeBackendDisabled}
}

func (d *disabledBackend) shutdownServer(context.Context, string, bool) error {
	return nil
}

func (d *disabledBackend) transformObotHostname(rawURL string) string {
	return rawURL
}

func (d *disabledBackend) remoteConfig(globalConfig RemoteMCPURLValidationConfig) (RemoteMCPURLValidationConfig, []string) {
	return globalConfig, nil
}

func (d *disabledBackend) listToolPreviewServers(context.Context) ([]toolPreviewServer, error) {
	return nil, nil
}

func (d *disabledBackend) requireRemoteOrVMCP(runtime types.Runtime) error {
	switch runtime {
	case types.RuntimeRemote, types.RuntimeVMCP:
		return nil
	default:
		return &ErrNotSupportedByBackend{
			Feature: fmt.Sprintf("hosted MCP runtime %q", runtime),
			Backend: RuntimeBackendDisabled,
		}
	}
}
