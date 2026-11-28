package gallery

import "testing"

func TestSortPhotosByName(t *testing.T) {
	a := Album{Photos: []Photo{
		{Filename: "02-hike.mp4"},
		{Filename: "10-end.mp4"},
		{Filename: "01-intro.mp4"},
	}}
	a.SortPhotosByName()

	want := []string{"01-intro.mp4", "02-hike.mp4", "10-end.mp4"}
	for i, p := range a.Photos {
		if p.Filename != want[i] {
			t.Fatalf("position %d: got %s, want %s", i, p.Filename, want[i])
		}
	}
}
