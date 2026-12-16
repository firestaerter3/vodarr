package newznab

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/vodarr/vodarr/internal/index"
)

func TestFileSizeInRSS(t *testing.T) {
	const wantSize = int64(2_147_483_648) // 2 GB

	movie := &index.Item{
		Type:     index.TypeMovie,
		XtreamID: 1,
		Name:     "Big Movie",
		FileSize: wantSize,
	}
	items := buildMovieRSSItems("http://localhost", []*index.Item{movie})
	if len(items) == 0 {
		t.Fatal("expected item")
	}
	it := items[0]
	if it.Size != wantSize {
		t.Errorf("Size = %d, want %d", it.Size, wantSize)
	}
	if it.Enclosure.Length != wantSize {
		t.Errorf("Enclosure.Length = %d, want %d", it.Enclosure.Length, wantSize)
	}
	var foundSize bool
	for _, attr := range it.Attrs {
		if attr.Name == "size" && attr.Value == "2147483648" {
			foundSize = true
		}
	}
	if !foundSize {
		t.Error("missing size attr with real file size")
	}
}

func TestFileSizeFallbackRSS(t *testing.T) {
	const fallback = int64(1024 * 1024 * 1024)

	movie := &index.Item{Type: index.TypeMovie, XtreamID: 2, Name: "No Size Movie"}
	items := buildMovieRSSItems("http://localhost", []*index.Item{movie})
	if items[0].Size != fallback {
		t.Errorf("Size = %d, want fallback %d", items[0].Size, fallback)
	}
}

func TestEpisodeFileSizeInRSS(t *testing.T) {
	const wantSize = int64(1_500_000_000)

	series := &index.Item{
		Type:     index.TypeSeries,
		XtreamID: 10,
		Name:     "Test Series",
		Episodes: []index.EpisodeItem{
			{EpisodeID: 1, Season: 1, EpisodeNum: 1, FileSize: wantSize},
		},
	}
	items := buildEpisodeRSSItems("http://localhost", []*index.Item{series}, 0, 0)
	if len(items) == 0 {
		t.Fatal("expected episode item")
	}
	it := items[0]
	if it.Size != wantSize {
		t.Errorf("episode Size = %d, want %d", it.Size, wantSize)
	}
	if it.Enclosure.Length != wantSize {
		t.Errorf("episode Enclosure.Length = %d, want %d", it.Enclosure.Length, wantSize)
	}
}

func TestDurationAttrInRSS(t *testing.T) {
	movie := &index.Item{
		Type:     index.TypeMovie,
		XtreamID: 1,
		Name:     "Duration Movie",
		Duration: 5565, // 01:32:45
	}
	items := buildMovieRSSItems("http://localhost", []*index.Item{movie})
	var found bool
	for _, attr := range items[0].Attrs {
		if attr.Name == "duration" && attr.Value == "5565" {
			found = true
		}
	}
	if !found {
		t.Error("missing duration attr")
	}
}

func TestBuildRSSMovie(t *testing.T) {
	items := []*index.Item{
		{
			Type:     index.TypeMovie,
			XtreamID: 42,
			Name:     "The Matrix",
			Year:     "1999",
			IMDBId:   "tt0133093",
			TMDBId:   "603",
		},
	}
	rssItems := buildMovieRSSItems("http://localhost:7878", items)
	rss := buildRSS("http://localhost:7878", rssItems, 0, len(rssItems))

	if len(rss.Channel.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(rss.Channel.Items))
	}

	item := rss.Channel.Items[0]
	if !strings.Contains(item.Title, "Matrix") {
		t.Errorf("title %q should contain 'Matrix'", item.Title)
	}
	if !strings.HasSuffix(item.Title, ".mkv") {
		t.Errorf("title %q should end with .mkv", item.Title)
	}
	if !strings.Contains(item.Title, "1999") {
		t.Errorf("title %q should contain year", item.Title)
	}

	// Check IMDB attr
	var foundIMDB bool
	for _, attr := range item.Attrs {
		if attr.Name == "imdbid" && attr.Value == "tt0133093" {
			foundIMDB = true
		}
	}
	if !foundIMDB {
		t.Error("missing imdbid attr")
	}
}

func TestBuildRSSCategory(t *testing.T) {
	movie := &index.Item{Type: index.TypeMovie, XtreamID: 1, Name: "Movie"}
	series := &index.Item{
		Type:     index.TypeSeries,
		XtreamID: 2,
		Name:     "Series",
		Episodes: []index.EpisodeItem{{EpisodeID: 1, Season: 1, EpisodeNum: 1}},
	}

	movieItems := buildMovieRSSItems("http://localhost", []*index.Item{movie})
	seriesItems := buildEpisodeRSSItems("http://localhost", []*index.Item{series}, 0, 0)

	rssMovie := buildRSS("http://localhost", movieItems, 0, len(movieItems))
	rssSeries := buildRSS("http://localhost", seriesItems, 0, len(seriesItems))

	checkCat := func(items []Item, expected string) {
		for _, item := range items {
			for _, attr := range item.Attrs {
				if attr.Name == "category" && attr.Value == expected {
					return
				}
			}
		}
		t.Errorf("expected category %q not found in attrs", expected)
	}
	checkCat(rssMovie.Channel.Items, "2000")
	checkCat(rssSeries.Channel.Items, "5000")
}

func TestBuildRSSEpisodeAttrs(t *testing.T) {
	series := &index.Item{
		Type:     index.TypeSeries,
		XtreamID: 10,
		Name:     "Breaking Bad",
		TVDBId:   "81189",
		Episodes: []index.EpisodeItem{
			{EpisodeID: 101, Season: 1, EpisodeNum: 1, Title: "Pilot", Ext: "mkv"},
			{EpisodeID: 102, Season: 1, EpisodeNum: 2, Title: "Cat's in the Bag", Ext: "mkv"},
			{EpisodeID: 201, Season: 2, EpisodeNum: 1, Title: "Seven Thirty-Seven", Ext: "mkv"},
		},
	}

	// All episodes
	allItems := buildEpisodeRSSItems("http://localhost:7878", []*index.Item{series}, 0, 0)
	if len(allItems) != 3 {
		t.Fatalf("expected 3 episode items, got %d", len(allItems))
	}

	// Check season/episode attrs on first item
	item := allItems[0]
	var foundSeason, foundEpisode bool
	for _, attr := range item.Attrs {
		if attr.Name == "season" && attr.Value == "1" {
			foundSeason = true
		}
		if attr.Name == "episode" && attr.Value == "1" {
			foundEpisode = true
		}
	}
	if !foundSeason {
		t.Error("missing season attr")
	}
	if !foundEpisode {
		t.Error("missing episode attr")
	}

	// Filter by season
	s2Items := buildEpisodeRSSItems("http://localhost:7878", []*index.Item{series}, 2, 0)
	if len(s2Items) != 1 {
		t.Fatalf("season 2 filter: expected 1 item, got %d", len(s2Items))
	}

	// Filter by season+ep
	s1e2Items := buildEpisodeRSSItems("http://localhost:7878", []*index.Item{series}, 1, 2)
	if len(s1e2Items) != 1 {
		t.Fatalf("season 1 ep 2 filter: expected 1 item, got %d", len(s1e2Items))
	}
	if !strings.Contains(s1e2Items[0].Title, "S01E02") {
		t.Errorf("title %q should contain S01E02", s1e2Items[0].Title)
	}

	// Download URL should contain episode_id
	if !strings.Contains(s1e2Items[0].Link, "episode_id=102") {
		t.Errorf("link %q should contain episode_id=102", s1e2Items[0].Link)
	}

	// All episode items must have isPermaLink="false" — prevents clients from
	// treating the GUID as a URL and requesting it (which would 404).
	for i, epItem := range allItems {
		if epItem.GUID.IsPermaLink != "false" {
			t.Errorf("episode item[%d] GUID.IsPermaLink = %q, want \"false\"", i, epItem.GUID.IsPermaLink)
		}
		if epItem.GUID.Value == "" {
			t.Errorf("episode item[%d] GUID.Value is empty", i)
		}
	}
}

func TestRSSXMLValid(t *testing.T) {
	items := []*index.Item{
		{Type: index.TypeMovie, XtreamID: 1, Name: "Test Movie", Year: "2020"},
	}
	rssItems := buildMovieRSSItems("http://localhost:7878", items)
	rss := buildRSS("http://localhost:7878", rssItems, 0, len(rssItems))

	data, err := xml.Marshal(rss)
	if err != nil {
		t.Fatalf("xml.Marshal: %v", err)
	}
	if !strings.Contains(string(data), "Test.Movie") {
		t.Errorf("marshalled XML missing movie title")
	}
}

func TestGUIDIsPermaLinkFalse(t *testing.T) {
	items := []*index.Item{
		{Type: index.TypeMovie, XtreamID: 42, Name: "Test Movie", Year: "2020"},
	}
	rssItems := buildMovieRSSItems("http://localhost:7878", items)
	if len(rssItems) == 0 {
		t.Fatal("expected at least one item")
	}
	guid := rssItems[0].GUID
	if guid.Value == "" {
		t.Error("GUID value should not be empty")
	}
	if guid.IsPermaLink != "false" {
		t.Errorf("GUID isPermaLink = %q, want \"false\"", guid.IsPermaLink)
	}

	// Verify it appears correctly in serialised XML
	data, err := xml.Marshal(buildRSS("http://localhost:7878", rssItems, 0, 1))
	if err != nil {
		t.Fatalf("xml.Marshal: %v", err)
	}
	if !strings.Contains(string(data), `isPermaLink="false"`) {
		t.Errorf("marshalled XML missing isPermaLink=\"false\": %s", string(data))
	}
}

func TestPubDateStable(t *testing.T) {
	item := &index.Item{
		Type:        index.TypeMovie,
		XtreamID:    1,
		Name:        "Stable Date Movie",
		ReleaseDate: "2021-06-15",
	}
	rssItems := buildMovieRSSItems("http://localhost:7878", []*index.Item{item})
	if len(rssItems) == 0 {
		t.Fatal("expected item")
	}
	date1 := rssItems[0].PubDate

	// Build again — date must be identical (not time.Now())
	rssItems2 := buildMovieRSSItems("http://localhost:7878", []*index.Item{item})
	date2 := rssItems2[0].PubDate

	if date1 != date2 {
		t.Errorf("PubDate is not stable: %q vs %q", date1, date2)
	}
	if strings.Contains(date1, "1970") {
		// If release date parses, we should not fall back to epoch
		t.Errorf("PubDate fell back to epoch for a known release date: %q", date1)
	}
}

func TestPubDateFallbackToEpoch(t *testing.T) {
	item := &index.Item{Type: index.TypeMovie, XtreamID: 1, Name: "No Date Movie"}
	rssItems := buildMovieRSSItems("http://localhost:7878", []*index.Item{item})
	if len(rssItems) == 0 {
		t.Fatal("expected item")
	}
	date1 := rssItems[0].PubDate
	if date1 == "" {
		t.Error("PubDate should not be empty")
	}

	// The fallback must be stable across calls — time.Now() would not be stable
	// and would cause Sonarr to re-grab every RSS sync.
	rssItems2 := buildMovieRSSItems("http://localhost:7878", []*index.Item{item})
	if date1 != rssItems2[0].PubDate {
		t.Errorf("fallback PubDate is not stable: %q vs %q", date1, rssItems2[0].PubDate)
	}

	// The fallback must not use the current year (it should be epoch: 1970).
	if !strings.Contains(date1, "1970") {
		t.Errorf("fallback PubDate should be Unix epoch (1970), got: %q", date1)
	}
}

func TestStripIPTVPrefix(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"┃NL┃ Lieve Mama", "Lieve Mama"},
		{"┃NL┃ HD ┃ Rough Diamonds", "Rough Diamonds"},
		{"| NL | Some Show", "Some Show"},
		{"| NL | HD | Some Show", "Some Show"},
		{"\t┃NL┃ Tabbed Show", "Tabbed Show"},
		{"No Prefix Show", "No Prefix Show"},
		{"Regular Movie Title", "Regular Movie Title"},
	}
	for _, c := range cases {
		got := stripIPTVPrefix(c.input)
		if got != c.want {
			t.Errorf("stripIPTVPrefix(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestBuildTitle(t *testing.T) {
	cases := []struct {
		item *index.Item
		want string
	}{
		{
			&index.Item{Name: "Blade Runner 2049", Year: "2017", ContainerExt: "mkv"},
			"Blade.Runner.2049.2017.WEB-DL.mkv",
		},
		{
			&index.Item{Name: "No Year", Year: "", ContainerExt: "mp4"},
			"No.Year.WEB-DL.mp4",
		},
		// Year field is empty but ReleaseDate has a year — buildTitle must use it.
		// This covers the sync fix that populates Year from ReleaseDate for series.
		{
			&index.Item{Name: "Release Date Only", Year: "", ReleaseDate: "2019-03-22", ContainerExt: "mkv"},
			"Release.Date.Only.2019.WEB-DL.mkv",
		},
		// IPTV prefix stripping + language token injection.
		// The prefix is removed from the name; the language token is injected
		// between the year and WEB-DL so Sonarr/Radarr custom formats can match.
		{
			&index.Item{Name: "┃NL┃ The Matrix", Year: "1999", ContainerExt: "mkv"},
			"The.Matrix.1999.DUTCH.WEB-DL.mkv",
		},
		{
			&index.Item{Name: "| NL | HD | Inception", Year: "2010", ContainerExt: "mkv"},
			"Inception.2010.DUTCH.WEB-DL.mkv",
		},
		// German IPTV prefix → GERMAN token.
		{
			&index.Item{Name: "┃DE┃ Das Boot", Year: "1981", ContainerExt: "mkv"},
			"Das.Boot.1981.GERMAN.WEB-DL.mkv",
		},
		// English IPTV prefix → no token injected (English is default).
		{
			&index.Item{Name: "┃UK┃ Peaky Blinders", Year: "2013", ContainerExt: "mkv"},
			"Peaky.Blinders.2013.WEB-DL.mkv",
		},
		// Dash year stripped (year already provided via item.Year).
		{
			&index.Item{Name: "Some Movie - 2021", Year: "2021", ContainerExt: "mkv"},
			"Some.Movie.2021.WEB-DL.mkv",
		},
		// Bracket year stripped.
		{
			&index.Item{Name: "Some Movie [2021]", Year: "2021", ContainerExt: "mkv"},
			"Some.Movie.2021.WEB-DL.mkv",
		},
		// Parenthesised year stripped.
		{
			&index.Item{Name: "Some Movie (2021)", Year: "2021", ContainerExt: "mkv"},
			"Some.Movie.2021.WEB-DL.mkv",
		},
		// NL GESPROKEN replaced with DUTCH.
		{
			&index.Item{Name: "Lieve Mama (NL GESPROKEN)", Year: "2018", ContainerExt: "mkv"},
			"Lieve.Mama.DUTCH.2018.WEB-DL.mkv",
		},
		{
			&index.Item{Name: "Some Show [NL Gesproken]", Year: "2022", ContainerExt: "mkv"},
			"Some.Show.DUTCH.2022.WEB-DL.mkv",
		},
		// HEVC kept in title (quality profile parsing).
		{
			&index.Item{Name: "The Matrix HEVC", Year: "1999", ContainerExt: "mkv"},
			"The.Matrix.HEVC.1999.WEB-DL.mkv",
		},
		// 4K kept in title.
		{
			&index.Item{Name: "Inception 4K - 2010", Year: "2010", ContainerExt: "mkv"},
			"Inception.4K.2010.WEB-DL.mkv",
		},
		{&index.Item{Name: "Entrega al límite (2026) [ES]", CanonicalName: "Runner", Year: "2026", ContainerExt: "avi"}, "Runner.2026.SPANISH.WEB-DL.avi"},
		{&index.Item{Name: "Runner (2026) [EN]", Year: "2026", ContainerExt: "mp4"}, "Runner.2026.WEB-DL.mp4"},
		{&index.Item{Name: "Movie [FR]", Year: "2020", ContainerExt: "mkv"}, "Movie.2020.FRENCH.WEB-DL.mkv"},
		{&index.Item{Name: "Film [de]   ", Year: "2020", ContainerExt: "mkv"}, "Film.2020.GERMAN.WEB-DL.mkv"},
		{&index.Item{Name: "Film [HD]", Year: "2020", ContainerExt: "mkv"}, "Film.[HD].2020.WEB-DL.mkv"},
		{&index.Item{Name: "Film [ES] extra", Year: "2020", ContainerExt: "mkv"}, "Film.[ES].extra.2020.WEB-DL.mkv"},
	}
	for _, c := range cases {
		got := buildTitle(c.item)
		if got != c.want {
			t.Errorf("buildTitle(%q year=%q releaseDate=%q) = %q, want %q",
				c.item.Name, c.item.Year, c.item.ReleaseDate, got, c.want)
		}
	}
}

func TestQualityAttrs(t *testing.T) {
	checkAttr := func(t *testing.T, items []Item, name, value string) {
		t.Helper()
		for _, item := range items {
			for _, attr := range item.Attrs {
				if attr.Name == name && attr.Value == value {
					return
				}
			}
		}
		t.Errorf("expected attr %s=%q not found", name, value)
	}
	noAttr := func(t *testing.T, items []Item, name string) {
		t.Helper()
		for _, item := range items {
			for _, attr := range item.Attrs {
				if attr.Name == name {
					t.Errorf("unexpected attr %s=%q present", name, attr.Value)
				}
			}
		}
	}

	hevcMovie := &index.Item{
		Type: index.TypeMovie, XtreamID: 1,
		Name: "Movie HEVC", Year: "2020",
	}
	fourKMovie := &index.Item{
		Type: index.TypeMovie, XtreamID: 2,
		Name: "Movie 4K", Year: "2020",
	}
	nlMovie := &index.Item{
		Type: index.TypeMovie, XtreamID: 3,
		Name: "Movie (NL GESPROKEN)", Year: "2020",
	}
	plainMovie := &index.Item{
		Type: index.TypeMovie, XtreamID: 4,
		Name: "Plain Movie", Year: "2020",
	}

	hevcItems := buildMovieRSSItems("http://localhost", []*index.Item{hevcMovie})
	fourKItems := buildMovieRSSItems("http://localhost", []*index.Item{fourKMovie})
	nlItems := buildMovieRSSItems("http://localhost", []*index.Item{nlMovie})
	plainItems := buildMovieRSSItems("http://localhost", []*index.Item{plainMovie})

	checkAttr(t, hevcItems, "video_codec", "x265")
	checkAttr(t, fourKItems, "resolution", "2160p")
	checkAttr(t, nlItems, "language", "nl") // (NL GESPROKEN) form

	noAttr(t, plainItems, "video_codec")
	noAttr(t, plainItems, "resolution")
	noAttr(t, plainItems, "language")
	noAttr(t, hevcItems, "resolution") // HEVC ≠ 4K
	noAttr(t, fourKItems, "video_codec")
}

func TestLangTitleTokenInEpisodeTitles(t *testing.T) {
	ep := index.EpisodeItem{EpisodeID: 1, Season: 1, EpisodeNum: 1, Ext: "mkv"}

	cases := []struct {
		seriesName  string
		wantToken   string // empty means token must NOT appear
		wantAbsent  string // additional token that must not appear
	}{
		// NL prefix → DUTCH in title
		{"┃NL┃ Verliefd op Ibiza", "DUTCH", ""},
		{"\t┃NL┃ Zwarte Tulp", "DUTCH", ""},
		{"| NL | Some Dutch Show", "DUTCH", ""},
		// DE prefix → GERMAN
		{"┃DE┃ Tatort", "GERMAN", ""},
		// FR prefix → FRENCH
		{"┃FR┃ Une Série", "FRENCH", ""},
		// English prefix → no token
		{"┃UK┃ British Show", "", "ENGLISH"},
		{"┃US┃ American Show", "", "ENGLISH"},
		// Plain name → no token
		{"Breaking Bad", "", "DUTCH"},
		// NL GESPROKEN form (no IPTV prefix) → DUTCH via sanitizeNameForTitle, not doubled
		{"Lieve Mama (NL GESPROKEN)", "DUTCH", ""},
	}

	for _, c := range cases {
		series := &index.Item{
			Type:     index.TypeSeries,
			XtreamID: 1,
			Name:     c.seriesName,
		}
		item := episodeToRSS("http://localhost", series, ep)
		if c.wantToken != "" && !strings.Contains(item.Title, c.wantToken) {
			t.Errorf("episodeToRSS(%q).Title = %q, want token %q", c.seriesName, item.Title, c.wantToken)
		}
		if c.wantToken == "" && c.wantAbsent != "" && strings.Contains(item.Title, c.wantAbsent) {
			t.Errorf("episodeToRSS(%q).Title = %q, must NOT contain %q", c.seriesName, item.Title, c.wantAbsent)
		}
		// Verify DUTCH does not appear twice (no double injection)
		if strings.Count(item.Title, "DUTCH") > 1 {
			t.Errorf("episodeToRSS(%q).Title = %q, DUTCH appears more than once", c.seriesName, item.Title)
		}
	}
}

func TestDispatcharrLanguageEpisodeTitle(t *testing.T) {
	ep := index.EpisodeItem{EpisodeID: 1, Season: 1, EpisodeNum: 1, Ext: "mkv"}
	series := &index.Item{Type: index.TypeSeries, Name: "Breaking Bad [ES]"}
	item := episodeToRSS("http://localhost", series, ep)
	if item.Title != "Breaking.Bad.S01E01.SPANISH.WEB-DL.mkv" {
		t.Errorf("episode title = %q", item.Title)
	}
	for _, attr := range item.Attrs {
		if attr.Name == "language" && attr.Value == "es" {
			return
		}
	}
	t.Fatal("expected episode language attribute es")
}

func TestDetectIPTVLanguage(t *testing.T) {
	cases := []struct {
		name     string
		wantLang string
	}{
		// NL prefix forms
		{"┃NL┃ Verliefd op Ibiza", "nl"},
		{"\t┃NL┃ Zwarte Tulp", "nl"},
		{"| NL | Some Dutch Show", "nl"},
		{"┃NL┃ HD┃ Some Show", "nl"},
		// Other languages via IPTV prefix
		{"┃DE┃ Some German Show", "de"},
		{"┃FR┃ Une Série", "fr"},
		{"┃UK┃ British Show", "en"},
		{"┃US┃ American Show", "en"},
		{"┃SE┃ Swedish Show", "sv"},
		{"┃TR┃ Türk Dizisi", "tr"},
		// No prefix — no language
		{"Breaking Bad", ""},
		{"Plain Movie Title", ""},
		{"Runner (2026) [ES]", "es"},
		{"Runner [en]   ", "en"},
		{"Runner [HD]", ""},
		{"Runner [4K]", ""},
		{"Runner [XX]", ""},
		{"Runner [ES] extra", ""},
		{"┃DE┃ Runner [ES]", "de"},
		// Unknown code in prefix — no language
		{"┃HD┃ Some Show", ""},
		{"┃4K┃ Some Movie", ""},
	}
	for _, c := range cases {
		got := detectIPTVLanguage(c.name)
		if got != c.wantLang {
			t.Errorf("detectIPTVLanguage(%q) = %q, want %q", c.name, got, c.wantLang)
		}
	}
}

func TestIPTVLanguageInRSSItems(t *testing.T) {
	checkLang := func(t *testing.T, items []Item, want string) {
		t.Helper()
		for _, item := range items {
			for _, attr := range item.Attrs {
				if attr.Name == "language" {
					if attr.Value != want {
						t.Errorf("language attr = %q, want %q", attr.Value, want)
					}
					return
				}
			}
		}
		t.Errorf("no language attr found, want %q", want)
	}
	noLang := func(t *testing.T, items []Item) {
		t.Helper()
		for _, item := range items {
			for _, attr := range item.Attrs {
				if attr.Name == "language" {
					t.Errorf("unexpected language attr %q", attr.Value)
				}
			}
		}
	}

	nlSeries := &index.Item{
		Type: index.TypeSeries, XtreamID: 1,
		Name:     "┃NL┃ Zwarte Tulp",
		Episodes: []index.EpisodeItem{{EpisodeID: 1, Season: 1, EpisodeNum: 1}},
	}
	deSeries := &index.Item{
		Type: index.TypeSeries, XtreamID: 2,
		Name:     "┃DE┃ Tatort",
		Episodes: []index.EpisodeItem{{EpisodeID: 1, Season: 1, EpisodeNum: 1}},
	}
	frMovie := &index.Item{
		Type: index.TypeMovie, XtreamID: 3,
		Name: "┃FR┃ Le Film", Year: "2021",
	}
	plainSeries := &index.Item{
		Type: index.TypeSeries, XtreamID: 4,
		Name:     "Breaking Bad",
		Episodes: []index.EpisodeItem{{EpisodeID: 1, Season: 1, EpisodeNum: 1}},
	}

	checkLang(t, buildEpisodeRSSItems("http://localhost", []*index.Item{nlSeries}, 0, 0), "nl")
	checkLang(t, buildEpisodeRSSItems("http://localhost", []*index.Item{deSeries}, 0, 0), "de")
	checkLang(t, buildMovieRSSItems("http://localhost", []*index.Item{frMovie}), "fr")
	noLang(t, buildEpisodeRSSItems("http://localhost", []*index.Item{plainSeries}, 0, 0))
}
