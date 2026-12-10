package web

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"sync"

	"github.com/andybalholm/brotli"
)

// DiskAsset returns the asset stored at a path on disk, with its
// pre-compressed variants.
//
// The cached copy is refreshed when the file's modification time or size
// changes. This lets local frontend edits take effect without a restart.
func DiskAsset(path string) (*Asset, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, false
	}
	key := filepath.Clean(path)
	diskCacheMu.Lock()
	defer diskCacheMu.Unlock()
	if cached, ok := diskCache[key]; ok &&
		cached.mtime == info.ModTime().UnixNano() && cached.size == info.Size() {
		return cached.asset, true
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	asset := &Asset{Name: filepath.Base(path), Plain: data}
	if gz, err := compressGzip(data); err == nil && worthCompressing(data, gz) {
		asset.Gzip = gz
	}
	if br, err := compressBrotli(data); err == nil && worthCompressing(data, br) {
		asset.Brotli = br
	}
	diskCache[key] = &diskCacheEntry{
		asset: asset,
		mtime: info.ModTime().UnixNano(),
		size:  info.Size(),
	}
	return asset, true
}

// diskCacheEntry is one cached disk asset.
type diskCacheEntry struct {
	asset *Asset
	mtime int64
	size  int64
}

var (
	diskCacheMu sync.Mutex
	diskCache   = map[string]*diskCacheEntry{}
)

// compressGzip returns the gzip-compressed form of data.
func compressGzip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// compressBrotli returns the brotli-compressed form of data.
func compressBrotli(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := brotli.NewWriterLevel(&buf, brotliQuality)
	if _, err := writer.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// worthCompressing reports whether the compressed form is meaningfully
// smaller than the original. Small assets are served as they are, because the
// encoding headers cost more than the bytes they save.
func worthCompressing(original, compressed []byte) bool {
	return len(compressed) < len(original)*9/10
}
