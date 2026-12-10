// Package web embeds the single-page frontend so that the server binary can
// serve the assets from any working directory.
package web

import (
	"embed"
	"io/fs"
	"sync"
)

//go:embed index.html app.js styles.css brand.svg
var embedded embed.FS

// Brotli quality used for the pre-compressed copies. Quality 11 gives the
// smallest assets, and the compression happens once at startup.
const brotliQuality = 11

// Asset is one frontend file together with its pre-compressed variants.
type Asset struct {
	// Name is the path of the asset inside the file system.
	Name string
	// Plain is the original content.
	Plain []byte
	// Gzip is the gzip-compressed content, nil when compressing it would
	// not pay off.
	Gzip []byte
	// Brotli is the brotli-compressed content, nil when compressing it
	// would not pay off.
	Brotli []byte
}

var (
	assetsOnce sync.Once
	assets     map[string]*Asset
)

// Assets returns the embedded frontend files with their pre-compressed
// variants. The compression runs once, on the first call.
func Assets() map[string]*Asset {
	assetsOnce.Do(func() {
		assets = map[string]*Asset{}
		entries, err := fs.ReadDir(embedded, ".")
		if err != nil {
			return
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			data, err := embedded.ReadFile(entry.Name())
			if err != nil {
				continue
			}
			asset := &Asset{Name: entry.Name(), Plain: data}
			if gz, err := compressGzip(data); err == nil && worthCompressing(data, gz) {
				asset.Gzip = gz
			}
			if br, err := compressBrotli(data); err == nil && worthCompressing(data, br) {
				asset.Brotli = br
			}
			assets[entry.Name()] = asset
		}
	})
	return assets
}

// FS returns the embedded frontend file system.
func FS() fs.FS { return embedded }
