package gallery

import (
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/cjs/purtypics/pkg/exif"
)

// Album represents a photo album
type Album struct {
	ID          string
	Title       string
	Description template.HTML
	Path        string
	Photos      []Photo
	Thumbnail   string // photo ID for album thumbnail
	CoverPhoto  string // custom cover photo from metadata
	CreatedAt   time.Time
	Rel         string   // directory relative to the source, "/" separated
	Children    []*Album // subfolders, set by buildTree
	Crumbs      []*Album // parent folders from the top down, set by buildTree
}

// Cover returns the photo shown on the album card: the chosen cover, the
// first photo that is not a video, the cover of the first subfolder or
// else the first video. A video has only a poster, often a dark frame.
func (a *Album) Cover() *Photo {
	for i := range a.Photos {
		if a.Photos[i].Filename == a.CoverPhoto {
			return &a.Photos[i]
		}
	}
	for i := range a.Photos {
		if !a.Photos[i].IsVideo {
			return &a.Photos[i]
		}
	}
	for _, c := range a.Children {
		if p := c.Cover(); p != nil {
			return p
		}
	}
	if len(a.Photos) > 0 {
		return &a.Photos[0]
	}
	return nil
}

// buildTree links each album to its parent folder. A parent folder without
// photos gets its own page, so it is added to the pages. It returns every
// page and the top-level entries, both in the order of albums.
func buildTree(albums []Album) (pages, top []*Album) {
	byRel := make(map[string]*Album, len(albums))
	for i := range albums {
		pages = append(pages, &albums[i])
		byRel[albums[i].Rel] = &albums[i]
	}

	var attach func(a *Album)
	attach = func(a *Album) {
		parentRel := path.Dir(a.Rel)
		if parentRel == "." {
			top = append(top, a)
			return
		}
		p, ok := byRel[parentRel]
		if !ok {
			p = &Album{
				ID:    strings.ReplaceAll(parentRel, "/", "-"),
				Title: formatTitle(path.Base(parentRel)),
				Rel:   parentRel,
			}
			byRel[parentRel] = p
			pages = append(pages, p)
			attach(p)
		}
		p.Children = append(p.Children, a)
	}
	for _, a := range pages[:len(albums)] {
		attach(a)
	}

	for _, a := range pages {
		for rel := path.Dir(a.Rel); rel != "."; rel = path.Dir(rel) {
			a.Crumbs = append([]*Album{byRel[rel]}, a.Crumbs...)
		}
	}
	return pages, top
}

// Photo represents a single photo
type Photo struct {
	ID          string
	Filename    string
	Title       string
	Description string
	Path        string
	Width       int
	Height      int
	AspectRatio string
	EXIF        *exif.EXIFData
	Thumbnails  map[string]string // size -> path
	IsVideo     bool
	VideoPath   string // Original video path
}

// supportedFormats lists all supported image and video formats
var supportedFormats = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".heif": true,
	".heic": true,
	".mov":  true,
	".mp4":  true,
	".avi":  true,
}

// ScanDirectory finds all albums under rootPath. Every directory that
// holds photos is an album, at any depth. It skips directories that start
// with "_" or ".", the themes directory at the root and outputPath. The
// default output directory is inside rootPath and holds thumbnails.
func ScanDirectory(rootPath, outputPath string) ([]Album, error) {
	absOut, err := filepath.Abs(outputPath)
	if err != nil {
		return nil, err
	}

	var albums []Album
	err = filepath.WalkDir(rootPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == rootPath {
				return err
			}
			return nil // skip unreadable directories
		}
		if !d.IsDir() || p == rootPath {
			return nil
		}

		rel, err := filepath.Rel(rootPath, p)
		if err != nil {
			return err
		}
		name := d.Name()
		if strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") || rel == "themes" {
			return filepath.SkipDir
		}
		if abs, err := filepath.Abs(p); err == nil && abs == absOut {
			return filepath.SkipDir
		}

		album, err := scanAlbum(p, filepath.ToSlash(rel))
		if err != nil {
			return nil // skip invalid albums
		}
		if len(album.Photos) > 0 {
			albums = append(albums, album)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return albums, nil
}

// scanAlbum reads the photos of one album. rel is the album directory
// relative to the source root, with "/" separators. The output has one
// flat directory per album, so the ID joins the path segments with "-".
// The title is the directory name, and the page shows its parents.
func scanAlbum(dir, rel string) (Album, error) {
	album := Album{
		ID:    strings.ReplaceAll(rel, "/", "-"),
		Title: formatTitle(path.Base(rel)),
		Path:  dir,
		Rel:   rel,
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return album, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !supportedFormats[ext] {
			continue
		}

		photo := Photo{
			ID:       strings.TrimSuffix(entry.Name(), ext),
			Filename: entry.Name(),
			Title:    strings.TrimSuffix(entry.Name(), ext),
			Path:     filepath.Join(dir, entry.Name()),
			IsVideo:  isVideoFormat(ext),
		}
		
		// Store original video path
		if photo.IsVideo {
			photo.VideoPath = photo.Path
		}

		album.Photos = append(album.Photos, photo)
	}

	// Use first photo as default thumbnail
	if len(album.Photos) > 0 {
		album.Thumbnail = album.Photos[0].ID
	}

	return album, nil
}

// formatTitle converts directory names to readable titles
func formatTitle(name string) string {
	// Replace underscores with spaces
	title := strings.ReplaceAll(name, "_", " ")
	// Basic title case (could be improved)
	return title
}


// isVideoFormat checks if the extension is a video format
func isVideoFormat(ext string) bool {
	videoFormats := map[string]bool{
		".mov": true,
		".mp4": true,
		".avi": true,
		".webm": true,
		".mkv": true,
	}
	return videoFormats[strings.ToLower(ext)]
}