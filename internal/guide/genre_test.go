package guide

import "testing"

func TestGenreFrom(t *testing.T) {
	tests := []struct {
		category, title string
		want            Genre
	}{
		{"Movie", "X", GenreFilm},
		{"Movie - Adult", "X", GenreFilm},
		{"News", "X", GenreNews},
		{"Social/Policical/Economics", "X", GenreFactual},
		{"Documentary", "X", GenreFactual},
		{"Entertainment", "X", GenreEntertainment},
		{"Leisure/Hobbies", "X", GenreEntertainment},
		{"Sports", "X", GenreSports},
		{"Sports Magazines", "X", GenreSports},
		{"Kids", "X", GenreKids},
		{"Music/Ballet/Dance", "X", GenreCulture},
		{"Arts/Culture", "X", GenreCulture},
		{"Original Language", "X", GenreNone},
		{"", "X", GenreNone},
		// The title tells only when the category does not.
		{"", "Elokuva: Barbie", GenreFilm},
		{"", "Eveon leffa: Molly's Game", GenreFilm},
		{"", "NHK NEWSLINE", GenreNews},
		{"", "Kymmenen uutiset", GenreNews},
		{"Kids", "Elokuva: Barbie", GenreKids},
	}
	for _, tt := range tests {
		if got := genreFrom(tt.category, tt.title); got != tt.want {
			t.Errorf("genreFrom(%q, %q) = %q, want %q", tt.category, tt.title, got, tt.want)
		}
	}
}
