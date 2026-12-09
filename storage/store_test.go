package storage

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	digest "github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.podman.io/storage/pkg/idtools"
	"go.podman.io/storage/pkg/lockfile"
	"go.podman.io/storage/pkg/reexec"
)

func TestMain(m *testing.M) {
	if reexec.Init() {
		return
	}
	os.Exit(m.Run())
}

func init() {
	reexec.Register("storageTestHoldLocks", holdLocksMain)
}

// holdLocksMain is a child process which locks the lock files in its arguments, closes stdout to indicate that it
// holds them, and unlocks them when stdin gets closed.
func holdLocksMain() {
	for _, path := range os.Args[1:] {
		lock, err := lockfile.GetLockFile(path)
		if err != nil {
			panic(err)
		}
		lock.Lock()
		defer lock.Unlock()
	}
	os.Stdout.Close()
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		panic(err)
	}
}

// holdLocks makes another process hold the lock files at paths until the returned function is called.
func holdLocks(t *testing.T, paths ...string) func() {
	cmd := reexec.Command(append([]string{"storageTestHoldLocks"}, paths...)...)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	_, err = io.ReadAll(stdout)
	require.NoError(t, err)
	return func() {
		require.NoError(t, stdin.Close())
		require.NoError(t, cmd.Wait())
	}
}

func newTestStore(t *testing.T, testOptions StoreOptions) Store {
	wd := t.TempDir()

	options := testOptions
	if testOptions.RunRoot == "" {
		options.RunRoot = filepath.Join(wd, "run")
	}
	if testOptions.GraphRoot == "" {
		options.GraphRoot = filepath.Join(wd, "root")
	}
	if testOptions.GraphDriverName == "" {
		options.GraphDriverName = "vfs"
	}
	if testOptions.GraphDriverOptions == nil {
		options.GraphDriverOptions = []string{}
	}
	if len(testOptions.UIDMap) == 0 {
		options.UIDMap = []idtools.IDMap{{
			ContainerID: 0,
			HostID:      os.Getuid(),
			Size:        1,
		}}
	}
	if len(testOptions.GIDMap) == 0 {
		options.GIDMap = []idtools.IDMap{{
			ContainerID: 0,
			HostID:      os.Getgid(),
			Size:        1,
		}}
	}

	store, err := GetStore(options)
	require.NoError(t, err)
	return store
}

func TestStore(t *testing.T) {
	pullOpts := map[string]string{"Test1": "test1", "Test2": "test2"}
	store := newTestStore(t, StoreOptions{
		PullOptions: pullOpts,
	})

	root := store.RunRoot()
	require.NotNil(t, root)

	root = store.GraphRoot()
	require.NotNil(t, root)

	root = store.GraphDriverName()
	require.NotNil(t, root)

	gopts := store.GraphOptions()
	assert.Equal(t, []string{}, gopts)

	store.UIDMap()
	store.GIDMap()

	opts := store.PullOptions()
	assert.Equal(t, pullOpts, opts)

	_, err := store.GraphDriver()
	require.Nil(t, err)

	_, err = store.CreateLayer("foo", "bar", nil, "", false, nil)
	require.Error(t, err)

	_, _, err = store.PutLayer("foo", "bar", nil, "", true, nil, nil)
	require.Error(t, err)

	_, err = store.CreateImage("foo", nil, "bar", "", nil)
	require.Error(t, err)

	_, err = store.CreateContainer("foo", nil, "bar", "layer", "", nil)
	require.Error(t, err)

	_, err = store.Metadata("foobar")
	require.Error(t, err)

	err = store.SetMetadata("foo", "bar")
	require.Error(t, err)

	exists := store.Exists("foobar")
	require.False(t, exists)

	_, err = store.Status()
	require.Nil(t, err)

	err = store.Delete("foobar")
	require.Error(t, err)

	err = store.DeleteLayer("foobar")
	require.Error(t, err)

	_, err = store.DeleteImage("foobar", true)
	require.Error(t, err)

	_, err = store.DeleteImage("foobar", false)
	require.Error(t, err)

	err = store.DeleteContainer("foobar")
	require.Error(t, err)

	err = store.DeleteContainer("foobar")
	require.Error(t, err)

	err = store.Wipe()
	require.Nil(t, err)

	_, err = store.Mount("foobar", "")
	require.Error(t, err)

	_, err = store.Unmount("foobar", true)
	require.Error(t, err)

	_, err = store.Unmount("foobar", false)
	require.Error(t, err)

	_, err = store.Mounted("foobar")
	require.Error(t, err)

	_, err = store.Changes("foobar", "foobar")
	require.Error(t, err)

	_, err = store.DiffSize("foobar", "foobar")
	require.Error(t, err)

	_, err = store.Diff("foobar", "foobar", nil)
	require.Error(t, err)

	_, err = store.ApplyDiff("foobar", nil)
	require.Error(t, err)

	var d digest.Digest
	_, err = store.LayersByCompressedDigest(d)
	require.Error(t, err)

	_, err = store.LayersByUncompressedDigest(d)
	require.Error(t, err)

	_, err = store.LayerSize("foobar")
	require.Error(t, err)

	_, _, err = store.LayerParentOwners("foobar")
	require.Error(t, err)

	_, err = store.Layers()
	require.Nil(t, err)

	_, err = store.Images()
	require.Nil(t, err)

	_, err = store.Containers()
	require.Nil(t, err)

	_, err = store.Names("foobar")
	require.Error(t, err)

	err = store.SetNames("foobar", nil)
	require.Error(t, err)

	_, err = store.ListImageBigData("foobar")
	require.Error(t, err)

	_, err = store.ImageBigData("foo", "bar")
	require.Error(t, err)

	_, err = store.ImageBigDataSize("foo", "bar")
	require.Error(t, err)

	_, err = store.ImageBigDataDigest("foo", "bar")
	require.Error(t, err)

	err = store.SetImageBigData("foo", "bar", nil, nil)
	require.Error(t, err)

	_, err = store.ImageSize("foobar")
	require.Error(t, err)

	_, err = store.ListContainerBigData("foobar")
	require.Error(t, err)

	_, err = store.ContainerBigData("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerBigDataSize("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerBigDataDigest("foo", "bar")
	require.Error(t, err)

	err = store.SetContainerBigData("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.ContainerSize("foobar")
	require.Error(t, err)

	_, err = store.Layer("foobar")
	require.Error(t, err)

	_, err = store.Image("foobar")
	require.Error(t, err)

	_, err = store.ImagesByTopLayer("foobar")
	require.Error(t, err)

	images, err := store.ImagesByDigest("foobar")
	require.NoError(t, err)
	assert.Equal(t, len(images), 0)

	_, err = store.Container("foobar")
	require.Error(t, err)

	_, err = store.ContainerByLayer("foobar")
	require.Error(t, err)

	_, err = store.ContainerDirectory("foobar")
	require.Error(t, err)

	err = store.SetContainerDirectoryFile("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.FromContainerDirectory("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerRunDirectory("foobar")
	require.Error(t, err)

	err = store.SetContainerRunDirectoryFile("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.FromContainerRunDirectory("foo", "bar")
	require.Error(t, err)

	_, _, err = store.ContainerParentOwners("foobar")
	require.Error(t, err)

	_, err = store.Lookup("foobar")
	require.Error(t, err)

	_, err = store.Shutdown(false)
	require.Nil(t, err)

	_, err = store.Shutdown(true)
	require.Nil(t, err)

	_, err = store.Version()
	require.Nil(t, err)

	// GetDigestLock returns digest-specific Locker.
	_, err = store.GetDigestLock(d)
	require.Error(t, err)

	store.Free()
	store.Free()
}

func TestWithSplitStore(t *testing.T) {
	wd := t.TempDir()

	pullOpts := map[string]string{"Test1": "test1", "Test2": "test2"}
	store := newTestStore(t, StoreOptions{
		ImageStore:  filepath.Join(wd, "imgstore"),
		PullOptions: pullOpts,
	})

	root := store.RunRoot()
	require.NotNil(t, root)

	root = store.GraphRoot()
	require.NotNil(t, root)

	root = store.GraphDriverName()
	require.NotNil(t, root)

	gopts := store.GraphOptions()
	assert.Equal(t, []string{}, gopts)

	store.UIDMap()
	store.GIDMap()

	opts := store.PullOptions()
	assert.Equal(t, pullOpts, opts)

	_, err := store.GraphDriver()
	require.Nil(t, err)

	_, err = store.CreateLayer("foo", "bar", nil, "", false, nil)
	require.Error(t, err)

	_, _, err = store.PutLayer("foo", "bar", nil, "", true, nil, nil)
	require.Error(t, err)

	_, err = store.CreateImage("foo", nil, "bar", "", nil)
	require.Error(t, err)

	_, err = store.CreateContainer("foo", nil, "bar", "layer", "", nil)
	require.Error(t, err)

	_, err = store.Metadata("foobar")
	require.Error(t, err)

	err = store.SetMetadata("foo", "bar")
	require.Error(t, err)

	exists := store.Exists("foobar")
	require.False(t, exists)

	_, err = store.Status()
	require.Nil(t, err)

	err = store.Delete("foobar")
	require.Error(t, err)

	err = store.DeleteLayer("foobar")
	require.Error(t, err)

	_, err = store.DeleteImage("foobar", true)
	require.Error(t, err)

	_, err = store.DeleteImage("foobar", false)
	require.Error(t, err)

	err = store.DeleteContainer("foobar")
	require.Error(t, err)

	err = store.DeleteContainer("foobar")
	require.Error(t, err)

	err = store.Wipe()
	require.Nil(t, err)

	_, err = store.Mount("foobar", "")
	require.Error(t, err)

	_, err = store.Unmount("foobar", true)
	require.Error(t, err)

	_, err = store.Unmount("foobar", false)
	require.Error(t, err)

	_, err = store.Mounted("foobar")
	require.Error(t, err)

	_, err = store.Changes("foobar", "foobar")
	require.Error(t, err)

	_, err = store.DiffSize("foobar", "foobar")
	require.Error(t, err)

	_, err = store.Diff("foobar", "foobar", nil)
	require.Error(t, err)

	_, err = store.ApplyDiff("foobar", nil)
	require.Error(t, err)

	var d digest.Digest
	_, err = store.LayersByCompressedDigest(d)
	require.Error(t, err)

	_, err = store.LayersByUncompressedDigest(d)
	require.Error(t, err)

	_, err = store.LayerSize("foobar")
	require.Error(t, err)

	_, _, err = store.LayerParentOwners("foobar")
	require.Error(t, err)

	_, err = store.Layers()
	require.Nil(t, err)

	_, err = store.Images()
	require.Nil(t, err)

	_, err = store.Containers()
	require.Nil(t, err)

	_, err = store.Names("foobar")
	require.Error(t, err)

	err = store.SetNames("foobar", nil)
	require.Error(t, err)

	_, err = store.ListImageBigData("foobar")
	require.Error(t, err)

	_, err = store.ImageBigData("foo", "bar")
	require.Error(t, err)

	_, err = store.ImageBigDataSize("foo", "bar")
	require.Error(t, err)

	_, err = store.ImageBigDataDigest("foo", "bar")
	require.Error(t, err)

	err = store.SetImageBigData("foo", "bar", nil, nil)
	require.Error(t, err)

	_, err = store.ImageSize("foobar")
	require.Error(t, err)

	_, err = store.ListContainerBigData("foobar")
	require.Error(t, err)

	_, err = store.ContainerBigData("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerBigDataSize("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerBigDataDigest("foo", "bar")
	require.Error(t, err)

	err = store.SetContainerBigData("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.ContainerSize("foobar")
	require.Error(t, err)

	_, err = store.Layer("foobar")
	require.Error(t, err)

	_, err = store.Image("foobar")
	require.Error(t, err)

	_, err = store.ImagesByTopLayer("foobar")
	require.Error(t, err)

	images, err := store.ImagesByDigest("foobar")
	require.NoError(t, err)
	assert.Equal(t, len(images), 0)

	_, err = store.Container("foobar")
	require.Error(t, err)

	_, err = store.ContainerByLayer("foobar")
	require.Error(t, err)

	_, err = store.ContainerDirectory("foobar")
	require.Error(t, err)

	err = store.SetContainerDirectoryFile("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.FromContainerDirectory("foo", "bar")
	require.Error(t, err)

	_, err = store.ContainerRunDirectory("foobar")
	require.Error(t, err)

	err = store.SetContainerRunDirectoryFile("foo", "bar", nil)
	require.Error(t, err)

	_, err = store.FromContainerRunDirectory("foo", "bar")
	require.Error(t, err)

	_, _, err = store.ContainerParentOwners("foobar")
	require.Error(t, err)

	_, err = store.Lookup("foobar")
	require.Error(t, err)

	_, err = store.Shutdown(false)
	require.Nil(t, err)

	_, err = store.Shutdown(true)
	require.Nil(t, err)

	_, err = store.Version()
	require.Nil(t, err)

	// GetDigestLock returns digest-specific Locker.
	_, err = store.GetDigestLock(d)
	require.Error(t, err)

	store.Free()
	store.Free()
}

func TestStoreMultiList(t *testing.T) {
	reexec.Init()

	store := newTestStore(t, StoreOptions{})

	_, err := store.CreateLayer("Layer", "", nil, "", false, nil)
	require.NoError(t, err)

	_, err = store.CreateImage("Image", nil, "Layer", "", nil)
	require.NoError(t, err)

	_, err = store.CreateContainer("Container", nil, "Image", "", "", nil)
	require.NoError(t, err)

	tests := []struct {
		options         MultiListOptions
		layerCounts     int
		imageCounts     int
		containerCounts int
	}{
		{
			options: MultiListOptions{
				Layers:     true,
				Images:     true,
				Containers: true,
			},
			layerCounts:     3,
			imageCounts:     1,
			containerCounts: 1,
		},

		{
			options: MultiListOptions{
				Layers:     true,
				Images:     false,
				Containers: false,
			},
			layerCounts:     3,
			imageCounts:     0,
			containerCounts: 0,
		},

		{
			options: MultiListOptions{
				Layers:     false,
				Images:     true,
				Containers: false,
			},
			layerCounts:     0,
			imageCounts:     1,
			containerCounts: 0,
		},

		{
			options: MultiListOptions{
				Layers:     false,
				Images:     false,
				Containers: true,
			},
			layerCounts:     0,
			imageCounts:     0,
			containerCounts: 1,
		},
	}

	for _, test := range tests {
		listResults, err := store.MultiList(test.options)
		require.NoError(t, err)
		require.Len(t, listResults.Layers, test.layerCounts)
		require.Len(t, listResults.Images, test.imageCounts)
		require.Len(t, listResults.Containers, test.containerCounts)
	}

	_, err = store.Shutdown(true)
	require.Nil(t, err)

	store.Free()
}

func TestStoreDelete(t *testing.T) {
	reexec.Init()

	store := newTestStore(t, StoreOptions{})

	options := MultiListOptions{
		Layers:     true,
		Images:     true,
		Containers: true,
	}

	expectedResult, err := store.MultiList(options)
	require.NoError(t, err)

	_, err = store.CreateLayer("LayerNoUsed", "", []string{"not-used"}, "", false, nil)
	require.NoError(t, err)

	_, err = store.CreateLayer("Layer", "", []string{"l1"}, "", false, nil)
	require.NoError(t, err)

	_, err = store.CreateImage("Image1", []string{"i1"}, "Layer", "", nil)
	require.NoError(t, err)

	_, err = store.CreateImage("Image", []string{"i"}, "Layer", "", nil)
	require.NoError(t, err)

	_, err = store.CreateContainer("Container", []string{"c"}, "Image", "", "", nil)
	require.NoError(t, err)

	_, err = store.CreateContainer("Container1", []string{"c1"}, "Image1", "", "", nil)
	require.NoError(t, err)

	err = store.DeleteContainer("Container")
	require.NoError(t, err)

	_, err = store.DeleteImage("Image", true)
	require.NoError(t, err)

	err = store.DeleteContainer("Container1")
	require.NoError(t, err)

	_, err = store.DeleteImage("Image1", true)
	require.NoError(t, err)

	err = store.DeleteLayer("LayerNoUsed")
	require.NoError(t, err)

	listResults, err := store.MultiList(options)
	require.NoError(t, err)

	require.Equal(t, expectedResult.Layers, listResults.Layers)
	require.Equal(t, expectedResult.Containers, listResults.Containers)
	require.Equal(t, expectedResult.Images, listResults.Images)

	_, err = store.Shutdown(true)
	require.Nil(t, err)

	store.Free()
}

// TestShutdownWithoutForceDoesNotWait checks that Shutdown(false) does not wait while another process holds the store's
// locks, still reports mounted layers then, and cleans up only when the locks are free.
func TestShutdownWithoutForceDoesNotWait(t *testing.T) {
	store := newTestStore(t, StoreOptions{})
	t.Cleanup(func() { _, _ = store.Shutdown(true) })
	layer, err := store.CreateLayer("", "", nil, "", false, nil)
	require.NoError(t, err)

	layersDir := store.GraphDriverName() + "-layers"
	graphLockPath := filepath.Join(store.GraphRoot(), "storage.lock")
	// Saving a layer holds the layer store's lock and the mount lock; mounting holds graphLock while it waits for them.
	saving := []string{
		filepath.Join(store.GraphRoot(), layersDir, "layers.lock"),
		filepath.Join(store.RunRoot(), layersDir, "mountpoints.lock"),
	}
	mounting := []string{graphLockPath}
	graphLock, err := lockfile.GetLockFile(graphLockPath)
	require.NoError(t, err)

	// shutdown runs Shutdown(false) while another process holds locks, and reports whether it cleaned up, which
	// Shutdown records as a write to graphLock.
	shutdown := func(locks ...string) (mounted []string, cleanedUp bool, err error) {
		graphLock.RLock()
		before, err := graphLock.GetLastWrite()
		graphLock.Unlock()
		require.NoError(t, err)
		release := func() {}
		if len(locks) > 0 {
			release = holdLocks(t, locks...)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			mounted, err = store.Shutdown(false)
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			release()
			t.Fatal("Shutdown(false) waited for a lock")
		}
		release()
		graphLock.RLock()
		defer graphLock.Unlock()
		_, cleanedUp, err2 := graphLock.ModifiedSince(before)
		require.NoError(t, err2)
		return mounted, cleanedUp, err
	}

	_, err = store.Mount(layer.ID, "")
	require.NoError(t, err)
	for _, locks := range [][]string{saving, mounting, nil} {
		mounted, cleanedUp, err := shutdown(locks...)
		require.ErrorIs(t, err, ErrLayerUsedByContainer)
		require.Equal(t, []string{layer.ID}, mounted)
		require.False(t, cleanedUp)
	}

	_, err = store.Unmount(layer.ID, false)
	require.NoError(t, err)
	for _, locks := range [][]string{saving, mounting} {
		mounted, cleanedUp, err := shutdown(locks...)
		require.NoError(t, err)
		require.Empty(t, mounted)
		require.False(t, cleanedUp)
	}
	mounted, cleanedUp, err := shutdown()
	require.NoError(t, err)
	require.Empty(t, mounted)
	require.True(t, cleanedUp)

	// A mount record of a layer the store does not have, as another store sharing the run directory leaves, is ignored.
	records, err := json.Marshal([]layerMountPoint{{ID: "not-a-layer-of-this-store", MountPoint: "/elsewhere", MountCount: 1}})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(store.RunRoot(), layersDir, "mountpoints.json"), records, 0o600))
	mounted, cleanedUp, err = shutdown()
	require.NoError(t, err)
	require.Empty(t, mounted)
	require.True(t, cleanedUp)
}
