package gallery

import "testing"

func TestSortPhotosByName(t *testing.T) {
	a := Album{Photos: []Photo{
		{Filename: "30-end.mp4"},
		{Filename: "10-lake.mp4"},
		{Filename: "2-hike.mp4"},
		{Filename: "1-intro.mp4"},
		{Filename: "03-camp.mp4"},
		{Filename: "b.mp4"},
		{Filename: "a.mp4"},
	}}
	a.SortPhotosByName()

	want := []string{
		"1-intro.mp4", "2-hike.mp4", "03-camp.mp4", "10-lake.mp4",
		"30-end.mp4", "a.mp4", "b.mp4",
	}
	for i, p := range a.Photos {
		if p.Filename != want[i] {
			t.Fatalf("position %d: got %s, want %s", i, p.Filename, want[i])
		}
	}
}
