package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/candango/nvimim/internal/release"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstallRelease_DowngradeLeavesNoStaleFiles(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.Path)
	mustMkdir(t, opts.CachePath)

	name := getTarballName(&release.Info{TagName: "v0.13.0"}, runtime.GOOS, runtime.GOARCH)
	if name == "" {
		t.Skip("unsupported platform")
	}
	root := strings.TrimSuffix(name, ".tar.gz")
	tarball := func(files ...string) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, f := range files {
			require.NoError(t, tw.WriteHeader(&tar.Header{
				Name: root + "/" + f, Typeflag: tar.TypeReg, Mode: 0o644, Size: 1}))
			_, err := tw.Write([]byte("x"))
			require.NoError(t, err)
		}
		require.NoError(t, tw.Close())
		require.NoError(t, gz.Close())
		return buf.Bytes()
	}
	tarballs := map[string][]byte{
		"v0.13.0": tarball("plugin/lsp.lua", "plugin/autoread.lua"),
		"v0.12.7": tarball("plugin/lsp.lua"),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for tag, data := range tarballs {
			if strings.Contains(r.URL.Path, tag) {
				_, _ = w.Write(data)
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	// The target already has leftovers, as in an installation made before the fix.
	leftover := filepath.Join(opts.Path, "0.12.7", "plugin", "leftover.lua")
	mustMkdir(t, filepath.Dir(leftover))
	require.NoError(t, os.WriteFile(leftover, []byte("x"), 0o644))

	for _, tag := range []string{"v0.13.0", "v0.12.7"} {
		info := &release.Info{
			TagName: tag,
			HtmlUrl: srv.URL + "/releases/tag/" + tag,
			Assets: []release.Asset{{Name: name,
				Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(tarballs[tag]))}},
		}
		require.NoError(t, installRelease(info, opts, nil, true))
	}

	assert.FileExists(t, filepath.Join(opts.Path, "0.12.7", "plugin", "lsp.lua"))
	assert.NoFileExists(t, filepath.Join(opts.Path, "0.12.7", "plugin", "autoread.lua"))
	assert.NoFileExists(t, leftover)
	assert.Equal(t, "0.12.7", readCurrentVersion(t, opts.Path))

	extracted, err := filepath.Glob(filepath.Join(opts.CachePath, "extract-*"))
	require.NoError(t, err)
	assert.Empty(t, extracted)
}

func TestInstallRelease_ExtractionFailureKeepsInstallation(t *testing.T) {
	opts := setupAppOpts(t)
	mustMkdir(t, opts.CachePath)
	name := getTarballName(&release.Info{TagName: "v0.12.7"}, runtime.GOOS, runtime.GOARCH)
	if name == "" {
		t.Skip("unsupported platform")
	}

	existing := filepath.Join(opts.Path, "0.12.7", "existing")
	mustMkdir(t, filepath.Dir(existing))
	require.NoError(t, os.WriteFile(existing, []byte("x"), 0o644))

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write(bytes.Repeat([]byte("not a tar"), 100))
	require.NoError(t, err)
	require.NoError(t, gz.Close())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	info := &release.Info{
		TagName: "v0.12.7",
		HtmlUrl: srv.URL + "/releases/tag/v0.12.7",
		Assets: []release.Asset{{Name: name,
			Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(buf.Bytes()))}},
	}
	require.Error(t, installRelease(info, opts, nil, true))
	assert.FileExists(t, existing)
	assert.NoFileExists(t, filepath.Join(opts.Path, "current"))
}
