//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"os"
	"testing"

	"github.com/beevik/etree"
	"github.com/stretchr/testify/require"
)

func TestAddRecent(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Cleanup(ClearRecentFiles)
	require.Equal(t, 1, ShellAddRecent("/tmp/a b.txt"))
	require.Equal(t, 1, ShellAddRecent("/tmp/a b.txt"))
	require.Equal(t, 1, ShellAddRecent("/tmp/c.txt"))
	doc := etree.NewDocument()
	require.NoError(t, doc.ReadFromFile(recentPath()))
	items := doc.Root().SelectElements("bookmark")
	require.Len(t, items, 2)
	require.Equal(t, "file:///tmp/a%20b.txt", items[0].SelectAttrValue("href", ""))
	require.Equal(t, "text/plain", items[0].FindElement(".//mime:mime-type").SelectAttrValue("type", ""))
	app := items[0].FindElement(".//bookmark:application")
	require.NotNil(t, app)
	require.Equal(t, "2", app.SelectAttrValue("count", ""))
	require.NoError(t, os.WriteFile(recentPath(), []byte("<broken"), 0o600))
	require.Zero(t, ShellAddRecent("/tmp/d.txt"))
	require.Equal(t, "/tmp/d.txt", RecentFiles()[0])
	data, err := os.ReadFile(recentPath())
	require.NoError(t, err)
	require.Equal(t, "<broken", string(data))
}
