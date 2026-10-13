package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUninstallCommandRequiresRelease(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)

	cmd := &UninstallCommand{appOpts: opts}
	err := cmd.Execute(nil)

	assert.EqualError(t, err, "uninstall requires exactly one release argument")
}

func TestUninstallCommandRemovesReleaseWithYesFlag(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)
	version := "0.11.5"
	releasePath := filepath.Join(opts.Path, version)
	mustMkdir(t, releasePath)
	require.NoError(t, os.WriteFile(filepath.Join(releasePath, "bin"),
		[]byte("nvim"), 0o755))

	cmd := &UninstallCommand{appOpts: opts, Yes: true}
	err := cmd.Execute([]string{version})

	require.NoError(t, err)
	assert.NoDirExists(t, releasePath)
}

func TestUninstallCommandDeclineKeepsRelease(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)
	version := "0.11.5"
	releasePath := filepath.Join(opts.Path, version)
	mustMkdir(t, releasePath)

	cmd := &UninstallCommand{
		appOpts: opts,
		stdin:   strings.NewReader("n\n"),
	}
	err := cmd.Execute([]string{version})

	require.NoError(t, err)
	assert.DirExists(t, releasePath)
}

func TestUninstallCommandRejectsCurrentRelease(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)
	version := "0.11.5"
	releasePath := filepath.Join(opts.Path, version)
	mustMkdir(t, releasePath)
	require.NoError(t, os.Symlink(releasePath,
		filepath.Join(opts.Path, "current")))

	cmd := &UninstallCommand{appOpts: opts, Yes: true}
	err := cmd.Execute([]string{version})

	assert.EqualError(t, err,
		"cannot uninstall current release 0.11.5; set another release first")
	assert.DirExists(t, releasePath)
}

func TestUninstallCommandRejectsPathTraversal(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)
	outsidePath := filepath.Join(filepath.Dir(opts.Path), "outside")
	mustMkdir(t, outsidePath)

	cmd := &UninstallCommand{appOpts: opts, Yes: true}
	err := cmd.Execute([]string{"../outside"})

	assert.EqualError(t, err, `invalid release "../outside"`)
	assert.DirExists(t, outsidePath)
}

func TestUninstallCommandReportsMissingRelease(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)

	cmd := &UninstallCommand{appOpts: opts, Yes: true}
	err := cmd.Execute([]string{"0.11.5"})

	assert.EqualError(t, err, "the release 0.11.5 is not installed")
}
