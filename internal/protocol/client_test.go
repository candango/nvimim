package protocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGithubTransport_ReleasesURL(t *testing.T) {
	gt, err := NewGithubTransport()
	require.NoError(t, err)

	directory, err := gt.Directory()
	require.NoError(t, err)
	assert.Equal(t, "https://api.github.com/repos/neovim/neovim/releases", directory["releases"])
}
