package gallery

import (
	"html/template"
	"io/fs"
	"os"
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
func scanAlbum(path, rel string) (Album, error) {
	segments := strings.Split(rel, "/")
	titles := make([]string, len(segments))
	for i, seg := range segments {
		titles[i] = formatTitle(seg)
	}

	album := Album{
		ID:    strings.Join(segments, "-"),
		Title: strings.Join(titles, " / "),
		Path:  path,
	}

	entries, err := os.ReadDir(path)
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
			Path:     filepath.Join(path, entry.Name()),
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