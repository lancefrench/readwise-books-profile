package readwise

import "time"

func ptr[T any](v T) *T { return &v }

// DemoCurrentlyReading returns realistic mock data modeled on Readwise Books API v1.
func DemoCurrentlyReading() []Book {
	t1 := time.Date(2026, 11, 20, 18, 30, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 2, 20, 15, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

	return []Book{
		{
			ID:               4815162,
			Title:            ptr("Mastery"),
			Author:           ptr("Robert Greene"),
			Status:           ShelfCurrentlyReading,
			Progress:         ptr(0.68),
			StartedReadingAt: &t1,
			Product: &Product{
				ID:                "100001",
				Title:             ptr("Mastery"),
				Author:            ptr("Robert Greene"),
				ISBN:              ptr("9780143124177"),
				PublishingDate:    ptr("2012-11-13"),
				PageCount:         ptr(352),
				CoverThumbnailURL: ptr("https://bookwise.com/product/cover/576523309531581700/mastery-robert-greene?w=320"),
				StoreURL:          ptr("https://readwise.io/books/9780670024964/"),
			},
			Created: &t1,
			Updated: &t3,
		},
		{
			ID:               4815163,
			Title:            ptr("Protocols: An Operating Manual for the Human Body"),
			Author:           ptr("Andrew D. Huberman"),
			Status:           ShelfCurrentlyReading,
			Progress:         ptr(0.34),
			StartedReadingAt: &t2,
			Product: &Product{
				ID:                "100002",
				Title:             ptr("Protocols: An Operating Manual for the Human Body"),
				Author:            ptr("Andrew D. Huberman"),
				ISBN:              ptr("9781668032145"),
				PublishingDate:    ptr("2025-09-09"),
				PageCount:         ptr(448),
				CoverThumbnailURL: ptr("https://bookwise.com/product/cover/577209405785321112/protocols-an-operating-manual-for-the-human-body-andrew-huberman?w=320"),
				StoreURL:          ptr("https://readwise.io/books/9781668032152/"),
			},
			Created: &t2,
			Updated: &t3,
		},
		{
			ID:               4815164,
			Title:            ptr("Situated: Find the People and Places That Bring Out Your Best"),
			Author:           ptr("Angela Duckworth"),
			Status:           ShelfCurrentlyReading,
			Progress:         ptr(0.15),
			StartedReadingAt: &t3,
			ManualTotalPages: ptr(320),
			Product:          nil, // Demonstrates graceful fallback when catalog product is null.
			Created:          &t3,
			Updated:          &t3,
		},
	}
}

// DemoFinished returns realistic finished books with 0.25-step ratings and reviews.
func DemoFinished() []Book {
	f1 := time.Date(2026, 12, 5, 21, 10, 0, 0, time.UTC)
	f2 := time.Date(2026, 11, 14, 19, 45, 0, 0, time.UTC)
	f3 := time.Date(2026, 10, 22, 22, 0, 0, 0, time.UTC)

	return []Book{
		{
			ID:                4815101,
			Title:             ptr("Designing Data-Intensive Applications"),
			Author:            ptr("Martin Kleppmann"),
			Status:            ShelfFinished,
			Progress:          ptr(1.0),
			FinishedReadingAt: &f1,
			Rating:            ptr(5.0),
			Review:            ptr("Still the gold standard on distributed systems trade-offs and storage internals."),
			Product: &Product{
				ID:                "100010",
				ISBN:              ptr("9781449373320"),
				PublishingDate:    ptr("2017-03-16"),
				PageCount:         ptr(616),
				CoverThumbnailURL: ptr("https://covers.openlibrary.org/b/isbn/9781449373320-M.jpg"),
				StoreURL:          ptr("https://bookwise.com/9781449373320/"),
			},
			Created: &f1,
			Updated: &f1,
		},
		{
			ID:                4815102,
			Title:             ptr("Project Hail Mary"),
			Author:            ptr("Andy Weir"),
			Status:            ShelfFinished,
			Progress:          ptr(1.0),
			FinishedReadingAt: &f2,
			Rating:            ptr(4.5),
			Review:            ptr("Pure problem-solving joy from start to finish."),
			Product: &Product{
				ID:                "100011",
				ISBN:              ptr("9780593135204"),
				PublishingDate:    ptr("2021-05-04"),
				PageCount:         ptr(496),
				CoverThumbnailURL: ptr("https://covers.openlibrary.org/b/isbn/9780593135204-M.jpg"),
				StoreURL:          ptr("https://bookwise.com/9780593135204/"),
			},
			Created: &f2,
			Updated: &f2,
		},
		{
			ID:                4815103,
			Title:             ptr("The Staff Engineer's Path"),
			Author:            ptr("Tanya Reilly"),
			Status:            ShelfFinished,
			Progress:          ptr(1.0),
			FinishedReadingAt: &f3,
			Rating:            ptr(4.25),
			Review:            ptr("Practical mental models for navigating technical leadership without losing touch with the code."),
			Product: &Product{
				ID:                "100012",
				ISBN:              ptr("9781098118730"),
				PublishingDate:    ptr("2022-10-11"),
				PageCount:         ptr(340),
				CoverThumbnailURL: ptr("https://covers.openlibrary.org/b/isbn/9781098118730-M.jpg"),
				StoreURL:          ptr("https://bookwise.com/9781098118730/"),
			},
			Created: &f3,
			Updated: &f3,
		},
	}
}

// DemoStats returns a realistic 2026 stats summary and 14-day session history.
func DemoStats(year int) (StatsSummary, []DayStats) {
	summary := StatsSummary{
		Period:           "year",
		Year:             ptr(year),
		BooksStarted:     21,
		BooksFinished:    17,
		SessionCount:     312,
		TotalTimeSeconds: 612840, // 170h 14m
		TotalXP:          2694210,
		ReadingDays:      188,
		TargetBooksRead:  ptr(24),
	}

	// 14 days ending on 2026-12-19 with a 6-day active streak.
	minutes := []int{25, 0, 40, 15, 0, 0, 30, 50, 20, 35, 60, 45, 25, 40}
	start := time.Date(year, 12, 6, 0, 0, 0, 0, time.UTC)
	days := make([]DayStats, len(minutes))
	for i, m := range minutes {
		d := start.AddDate(0, 0, i)
		sessions := 0
		if m > 0 {
			sessions = 1
		}
		days[i] = DayStats{
			Date:             d.Format("2006-01-02"),
			SessionCount:     sessions,
			TotalTimeSeconds: m * 60,
			TotalXP:          m * 240,
		}
	}
	return summary, days
}

// DemoLatestSessions returns mock latest sessions for the demo currently-reading books
// to demonstrate the two-tone Readwise Books progress bar (prior progress + latest session delta).
func DemoLatestSessions() map[int64]Session {
	return map[int64]Session{
		4815162: {ID: 9001, BookID: 4815162, TotalTimeSeconds: ptr(3900), PercentAtStart: ptr(0.59), PercentAtEnd: ptr(0.68)},
		4815163: {ID: 9002, BookID: 4815163, TotalTimeSeconds: ptr(2100), PercentAtStart: ptr(0.28), PercentAtEnd: ptr(0.34)},
		4815164: {ID: 9003, BookID: 4815164, TotalTimeSeconds: ptr(1500), PercentAtStart: ptr(0.08), PercentAtEnd: ptr(0.15)},
	}
}
