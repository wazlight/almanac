package news

// SourceSeed defines a curated default RSS/Atom feed.
type SourceSeed struct {
	ID    string
	Name  string
	URL   string
	Lang  string
	Topic string
}

// DefaultSources lists curated live RU & EN RSS/Atom feeds requiring zero API keys.
var DefaultSources = []SourceSeed{
	// Tech
	{ID: "habr", Name: "Habr", URL: "https://habr.com/ru/rss/articles/?fl=ru", Lang: "ru", Topic: "tech"},
	{ID: "arstechnica", Name: "Ars Technica", URL: "https://feeds.arstechnica.com/arstechnica/index", Lang: "en", Topic: "tech"},
	{ID: "verge", Name: "The Verge", URL: "https://www.theverge.com/rss/index.xml", Lang: "en", Topic: "tech"},

	// Science
	{ID: "nplus1", Name: "N+1", URL: "https://nplus1.ru/rss", Lang: "ru", Topic: "science"},
	{ID: "nasa", Name: "NASA Breaking News", URL: "https://www.nasa.gov/rss/dyn/breaking_news.rss", Lang: "en", Topic: "science"},
	{ID: "sciencedaily", Name: "ScienceDaily", URL: "https://www.sciencedaily.com/rss/top/science.xml", Lang: "en", Topic: "science"},

	// Business
	{ID: "rbc", Name: "РБК", URL: "https://rssexport.rbc.ru/rbcnews/news/30/full.rss", Lang: "ru", Topic: "business"},
	{ID: "vcru", Name: "VC.ru", URL: "https://vc.ru/rss", Lang: "ru", Topic: "business"},
	{ID: "bbc_business", Name: "BBC Business", URL: "https://feeds.bbci.co.uk/news/business/rss.xml", Lang: "en", Topic: "business"},

	// Culture
	{ID: "kommersant_culture", Name: "Коммерсантъ Культура", URL: "https://www.kommersant.ru/RSS/section-culture.xml", Lang: "ru", Topic: "culture"},
	{ID: "guardian_culture", Name: "The Guardian Culture", URL: "https://www.theguardian.com/culture/rss", Lang: "en", Topic: "culture"},

	// Games
	{ID: "dtf", Name: "DTF", URL: "https://dtf.ru/rss", Lang: "ru", Topic: "games"},
	{ID: "polygon", Name: "Polygon", URL: "https://www.polygon.com/rss/index.xml", Lang: "en", Topic: "games"},

	// Sport
	{ID: "sportsru", Name: "Sports.ru", URL: "https://www.sports.ru/rss/all_news.xml", Lang: "ru", Topic: "sport"},
	{ID: "bbc_sport", Name: "BBC Sport", URL: "https://feeds.bbci.co.uk/sport/rss.xml", Lang: "en", Topic: "sport"},

	// Health / Lifestyle
	{ID: "lifehacker_ru", Name: "Лайфхакер", URL: "https://lifehacker.ru/feed/", Lang: "ru", Topic: "health"},
	{ID: "bbc_health", Name: "BBC Health", URL: "https://feeds.bbci.co.uk/news/health/rss.xml", Lang: "en", Topic: "health"},

	// World
	{ID: "tass", Name: "ТАСС", URL: "https://tass.ru/rss/v2.xml", Lang: "ru", Topic: "world"},
	{ID: "bbc_world", Name: "BBC World", URL: "https://feeds.bbci.co.uk/news/world/rss.xml", Lang: "en", Topic: "world"},
}
