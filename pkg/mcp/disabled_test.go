package mcp

import (
	"testing"

	"github.com/obot-platform/obot/apiclient/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDisabledBackendAllowsRemoteAndVMCP(t *testing.T) {
	t.Parallel()

	backend := newDisabledBackend()
	for _, runtime := range []types.Runtime{types.RuntimeRemote, types.RuntimeVMCP} {
		t.Run(string(runtime), func(t *testing.T) {
			t.Parallel()

			server := ServerConfig{Runtime: runtime, URL: "https://example.com/mcp"}
			got, err := backend.ensureServerDeployment(t.Context(), server)
			require.NoError(t, err)
			assert.Equal(t, server, got)
			require.NoError(t, backend.deployServer(t.Context(), server))
		})
	}
}

func TestDisabledBackendRejectsHostedRuntimes(t *testing.T) {
	t.Parallel()

	backend := newDisabledBackend()
	for _, runtime := range []types.Runtime{
		types.RuntimeNPX,
		types.RuntimeUVX,
		types.RuntimeContainerized,
		types.RuntimeOpenAPI,
	} {
		t.Run(string(runtime), func(t *testing.T) {
			t.Parallel()

			_, err := backend.ensureServerDeployment(t.Context(), ServerConfig{Runtime: runtime})
			var unsupported *ErrNotSupportedByBackend
			require.ErrorAs(t, err, &unsupported)
			assert.Equal(t, RuntimeBackendDisabled, unsupported.Backend)

			err = backend.deployServer(t.Context(), ServerConfig{Runtime: runtime})
			require.ErrorAs(t, err, &unsupported)
		})
	}
}

func TestDisabledBackendNoOpHelpers(t *testing.T) {
	t.Parallel()

	backend := newDisabledBackend()
	assert.Equal(t, "https://example.com", backend.transformObotHostname("https://example.com"))

	cfg, allowlist := backend.remoteConfig(RemoteMCPURLValidationConfig{AllowPrivateIPMCP: true})
	assert.True(t, cfg.AllowPrivateIPMCP)
	assert.Nil(t, allowlist)

	servers, err := backend.listToolPreviewServers(t.Context())
	require.NoError(t, err)
	assert.Nil(t, servers)

	require.NoError(t, backend.shutdownServer(t.Context(), "any", true))

	_, err = backend.getServerDetails(t.Context(), "any")
	require.ErrorIs(t, err, ErrServerNotRunning)

	_, err = backend.streamServerLogs(t.Context(), "any")
	var unsupported *ErrNotSupportedByBackend
	require.ErrorAs(t, err, &unsupported)
}
