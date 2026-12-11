// Tests for single-flight, lock-free-decode image loading.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
	"github.com/stretchr/testify/require"
)

func stubDecode(t *testing.T, fn func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit)) {
	t.Helper()
	old := imageDecode
	imageDecode = fn
	t.Cleanup(func() { imageDecode = old })
}

func imgFit() imbuf.ImageFit {
	return imbuf.ImageFit{Fit: 1, BoxW: 4, BoxH: 4, PosX: 0.5, PosY: 0.5}
}

func TestImageSlowDecodeDoesNotBlockOtherKeys(t *testing.T) {
	ImageExit()
	defer ImageExit()
	release, started := make(chan struct{}), make(chan struct{})
	stubDecode(t, func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
		if src == "a" {
			close(started)
			<-release
		}
		return &imbuf.ImBuf{Size: 1}, f
	})
	go ImageCacheGet("a", imgFit())
	<-started
	done := make(chan struct{})
	go func() {
		ImageCacheGet("b", imgFit())
		ImageStats()
		ImageFrameBegin()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("key b blocked by a slow decode of key a")
	}
	close(release)
}

func TestImageSingleFlight(t *testing.T) {
	ImageExit()
	defer ImageExit()
	var calls atomic.Int32
	release := make(chan struct{})
	stubDecode(t, func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
		calls.Add(1)
		<-release
		return &imbuf.ImBuf{Size: 1}, f
	})
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() { defer wg.Done(); ImageCacheGet("a", imgFit()) }()
	}
	require.Eventually(t, func() bool { return calls.Load() == 1 }, 5*time.Second, time.Millisecond)
	require.Equal(t, 1, ImageStats().Pending)
	close(release)
	wg.Wait()
	require.Equal(t, int32(1), calls.Load())
	require.Equal(t, 1, ImagePoll())
	first := ImageCacheGet("a", imgFit())
	require.NotNil(t, first)
	for range 4 {
		require.Same(t, first, ImageCacheGet("a", imgFit()))
	}
	require.Equal(t, int32(1), calls.Load())
	require.Equal(t, 1, ImageStats().Decoded)
}

func TestImageDroppedDuringFlight(t *testing.T) {
	for name, drop := range map[string]func(){
		"exit":   ImageExit,
		"forget": nil,
	} {
		t.Run(name, func(t *testing.T) {
			ImageExit()
			defer ImageExit()
			release, started := make(chan struct{}), make(chan struct{})
			stubDecode(t, func(_ string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
				close(started)
				<-release
				return &imbuf.ImBuf{Size: 8}, f
			})
			ctx := &Context{}
			imageNoteWaiter(ctx, "a", Rect{Xmin: 0, Xmax: 1})
			done := make(chan struct{})
			go func() { ImageCacheGet("a", imgFit()); close(done) }()
			<-started
			if drop != nil {
				drop()
			} else {
				imageForgetContext(ctx)
				ClearImageCache()
				ImageFrameBegin()
				ImageFrameBegin()
			}
			close(release)
			<-done
			imageMu.Lock()
			for _, s := range imageCache.sources {
				require.Empty(t, s.waiters)
			}
			imageMu.Unlock()
			if drop != nil {
				require.Equal(t, 0, ImagePoll())
				st := ImageStats()
				require.Zero(t, st.Entries)
				require.Zero(t, st.Pending)
				require.Zero(t, st.Bytes)
				return
			}
			require.Equal(t, 1, ImagePoll())
			require.Equal(t, 1, ImageStats().Entries)
		})
	}
}

func TestImageStress(t *testing.T) {
	ImageExit()
	defer ImageExit()
	var n atomic.Int32
	stubDecode(t, func(src string, f imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
		k := n.Add(1)
		if k%3 == 0 {
			time.Sleep(time.Duration(k%5) * 100 * time.Microsecond)
		}
		if k%4 == 0 {
			return nil, f
		}
		return &imbuf.ImBuf{Size: 16}, f
	})
	keys := []string{"a", "b", "c", "d", "e"}
	var wg sync.WaitGroup
	for g := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := &Context{}
			for i := range 300 {
				k := keys[(g+i)%len(keys)]
				switch (g + i) % 7 {
				case 0:
					ClearImageCache()
				case 1:
					imageForgetContext(ctx)
				case 2:
					ImageTick()
					ImageFrameBegin()
				case 3:
					ImagePoll()
				case 4:
					imageNoteWaiter(ctx, k, Rect{Xmin: 0, Xmax: 1})
				default:
					ImageCacheGet(k, imgFit())
				}
			}
		}()
	}
	wg.Wait()
	for range 3 {
		ImagePoll()
	}
	require.Equal(t, 0, ImageStats().Pending)
	imageMu.Lock()
	defer imageMu.Unlock()
	require.Empty(t, imageCache.done)
	for _, e := range imageCache.entries {
		require.Nil(t, e.req)
	}
}
