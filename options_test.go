package clistats

import (
	"net"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewDoesNotShareDefaultOptions(t *testing.T) {
	defaultPort := DefaultOptions.ListenPort

	// Keep the default port busy so that Start falls back to a random port.
	listener, err := net.Listen("tcp", net.JoinHostPort(DefaultOptions.ListenHost, strconv.Itoa(defaultPort)))
	if err == nil {
		defer func() {
			_ = listener.Close()
		}()
	}

	client, err := New()
	require.Nil(t, err)
	require.Nil(t, client.Start())
	defer func() {
		_ = client.Stop()
	}()
	require.NotEqual(t, defaultPort, client.Options.ListenPort)

	require.Equal(t, defaultPort, DefaultOptions.ListenPort, "Start changed the package defaults")

	other, err := New()
	require.Nil(t, err)
	require.Equal(t, defaultPort, other.Options.ListenPort)
}
