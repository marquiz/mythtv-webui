package guide

import (
	"regexp"
	"strings"
)

// genreWords maps words in MythTV's category names to genres; the first
// match wins. The names come from the DVB content classes, e.g.
// "Social/Policical/Economics" (sic), where "Movie" also covers drama series.
var genreWords = []struct {
	word  string
	genre Genre
}{
	{"documentary", GenreFactual},
	{"social", GenreFactual},
	{"education", GenreFactual},
	{"science", GenreFactual},
	{"news", GenreNews},
	{"sport", GenreSports},
	{"kids", GenreKids},
	{"children", GenreKids},
	{"movie", GenreFilm},
	{"drama", GenreFilm},
	{"series", GenreFilm},
	{"music", GenreCulture},
	{"arts", GenreCulture},
	{"entertainment", GenreEntertainment},
	{"show", GenreEntertainment},
	{"leisure", GenreEntertainment},
}

// Titles that tell the genre on channels that send no category, e.g.
// "Elokuva: Barbie" and "NHK NEWSLINE".
var (
	filmTitleRE = regexp.MustCompile(`(?i)\b(elokuva|leffa):`)
	newsTitleRE = regexp.MustCompile(`(?i)(\bnews|uutiset\b)`)
)

// genreFrom returns the genre for a MythTV category, or guesses it from the
// title if the category does not tell.
func genreFrom(category, title string) Genre {
	category = strings.ToLower(category)
	for _, g := range genreWords {
		if strings.Contains(category, g.word) {
			return g.genre
		}
	}
	if filmTitleRE.MatchString(title) {
		return GenreFilm
	}
	if newsTitleRE.MatchString(title) {
		return GenreNews
	}
	return GenreNone
}
