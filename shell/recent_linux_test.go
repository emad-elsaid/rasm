//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"os"
	"testing"

	"github.com/beevik/etree"
	"github.com/stretchr/testify/require"
)

func TestSession_AddRecent(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var s, other Session

	s.SetAppID("editor")
	other.SetAppID("viewer")
	require.Equal(t, 1, s.AddRecent("/tmp/a b.txt"))
	require.Equal(t, 1, other.AddRecent("/tmp/a b.txt"))
	require.Equal(t, 1, s.AddRecent("/tmp/a b.txt"))
	require.Equal(t, 1, s.AddRecent("/tmp/c.txt"))

	doc := etree.NewDocument()
	require.NoError(t, doc.ReadFromFile(recentPath()))

	items := doc.Root().SelectElements("bookmark")

	require.Len(t, items, 2)
	require.Equal(t, "file:///tmp/a%20b.txt", items[0].SelectAttrValue("href", ""))
	require.Equal(t, "text/plain", items[0].FindElement(".//mime:mime-type").SelectAttrValue("type", ""))

	apps := items[0].FindElements(".//bookmark:application")
	require.Len(t, apps, 2)
	require.Equal(t, "editor", apps[0].SelectAttrValue("name", ""))
	require.Equal(t, "2", apps[0].SelectAttrValue("count", ""))
	require.Equal(t, "viewer", apps[1].SelectAttrValue("name", ""))
	require.Equal(t, "1", apps[1].SelectAttrValue("count", ""))

	require.NoError(t, os.WriteFile(recentPath(), []byte("<broken"), 0o600))
	require.Zero(t, s.AddRecent("/tmp/d.txt"))
	require.Equal(t, "/tmp/d.txt", s.RecentFiles()[0])
	require.Equal(t, []string{"/tmp/a b.txt"}, other.RecentFiles())

	data, err := os.ReadFile(recentPath())
	require.NoError(t, err)
	require.Equal(t, "<broken", string(data))
}
