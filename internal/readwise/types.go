package readwise

import "time"

// Shelf / status values from Readwise Books API v1.
const (
	ShelfCurrentlyReading = "currently_reading"
	ShelfFinished         = "finished"
	ShelfWantToRead       = "want_to_read"
	ShelfPaused           = "paused"
	ShelfDidNotFinish     = "did_not_finish"
	ShelfInterested       = "interested"
	ShelfUnsorted         = "unsorted"
	ShelfDeleted          = "deleted"
)

// Book represents an entry in a user's Readwise Books library.
// Works for both the private /books endpoint and the /public/{profile_id}/books endpoint.
type Book struct {
	ID                 int64      `json:"id"`
	Title              *string    `json:"title"`
	Author             *string    `json:"author"`
	Status             string     `json:"status"`
	IsPrivate          bool       `json:"is_private"`
	CreationOrigin     string     `json:"creation_origin"`
	Progress           *float64   `json:"progress"`
	StartedReadingAt   *time.Time `json:"started_reading_at"`
	FinishedReadingAt  *time.Time `json:"finished_reading_at"`
	StatusChangedAt    *time.Time `json:"status_changed_at"`
	Rating             *float64   `json:"rating"`
	Review             *string    `json:"review"`
	Note               *string    `json:"note"`
	ManualTotalPages   *int       `json:"manual_total_pages"`
	ManualTotalSeconds *int       `json:"manual_total_seconds"`
	ListIDs            []string   `json:"list_ids"`
	Product            *Product   `json:"product"`
	Created            *time.Time `json:"created"`
	Updated            *time.Time `json:"updated"`
}

// Product represents a matched catalog edition in Readwise Books.
type Product struct {
	ID                string  `json:"id"`
	Title             *string `json:"title"`
	Author            *string `json:"author"`
	Format            *string `json:"format"`
	ISBN              *string `json:"isbn"`
	ASIN              *string `json:"asin"`
	LanguageCode      *string `json:"language_code"`
	PublishingDate    *string `json:"publishing_date"`
	PageCount         *int    `json:"page_count"`
	WordCount         *int    `json:"word_count"`
	Summary           *string `json:"summary"`
	CoverURL          *string `json:"cover_url"`
	CoverThumbnailURL *string `json:"cover_thumbnail_url"`
	StoreURL          *string `json:"store_url"`
}

// DisplayTitle returns the best available title for a book.
func (b Book) DisplayTitle() string {
	if b.Title != nil && *b.Title != "" {
		return *b.Title
	}
	if b.Product != nil && b.Product.Title != nil && *b.Product.Title != "" {
		return *b.Product.Title
	}
	return "Untitled"
}

// DisplayAuthor returns the best available author string, or empty if unknown.
func (b Book) DisplayAuthor() string {
	if b.Author != nil && *b.Author != "" {
		return *b.Author
	}
	if b.Product != nil && b.Product.Author != nil && *b.Product.Author != "" {
		return *b.Product.Author
	}
	return ""
}

// DisplayURL returns the Bookwise store URL if matched, or empty string.
func (b Book) DisplayURL() string {
	if b.Product != nil && b.Product.StoreURL != nil {
		return *b.Product.StoreURL
	}
	return ""
}

// DisplayCoverURL returns the thumbnail cover URL if available, falling back to full cover URL.
func (b Book) DisplayCoverURL() string {
	if b.Product == nil {
		return ""
	}
	if b.Product.CoverThumbnailURL != nil && *b.Product.CoverThumbnailURL != "" {
		return *b.Product.CoverThumbnailURL
	}
	if b.Product.CoverURL != nil && *b.Product.CoverURL != "" {
		return *b.Product.CoverURL
	}
	return ""
}

// TotalPages returns manual_total_pages if set, otherwise product.page_count.
func (b Book) TotalPages() int {
	if b.ManualTotalPages != nil && *b.ManualTotalPages > 0 {
		return *b.ManualTotalPages
	}
	if b.Product != nil && b.Product.PageCount != nil && *b.Product.PageCount > 0 {
		return *b.Product.PageCount
	}
	return 0
}

// PublishedYear extracts the 4-digit year from product.publishing_date if available.
func (b Book) PublishedYear() string {
	if b.Product != nil && b.Product.PublishingDate != nil && len(*b.Product.PublishingDate) >= 4 {
		return (*b.Product.PublishingDate)[:4]
	}
	return ""
}

// BookListResponse is the paginated response from GET /books or GET /public/{profile_id}/books.
type BookListResponse struct {
	Results []Book  `json:"results"`
	Next    *string `json:"next"`
}

// StatsSummary is the response from GET /stats/summary (and compatible with /public/{profile_id}/stats).
type StatsSummary struct {
	Period           string  `json:"period"`
	Year             *int    `json:"year"`
	Username         *string `json:"username"`
	BooksStarted     int     `json:"books_started"`
	BooksFinished    int     `json:"books_finished"`
	SessionCount     int     `json:"session_count"`
	TotalTimeSeconds int     `json:"total_time_seconds"`
	TotalXP          int     `json:"total_xp"`
	ReadingDays      int     `json:"reading_days"`
	TargetBooksRead  *int    `json:"target_books_read"`
}

// DayStats is one day in GET /stats/sessions-by-day.
type DayStats struct {
	Date             string  `json:"date"`
	SessionCount     int     `json:"session_count"`
	TotalTimeSeconds int     `json:"total_time_seconds"`
	TotalXP          int     `json:"total_xp"`
	BookIDs          []int64 `json:"book_ids"`
}

// SessionsByDayResponse is the response from GET /stats/sessions-by-day.
type SessionsByDayResponse struct {
	Results []DayStats `json:"results"`
}

// Session represents a single reading session from GET /books/api/v1/sessions.
type Session struct {
	ID               int64      `json:"id"`
	BookID           int64      `json:"book_id"`
	StartedAt        time.Time  `json:"started_at"`
	EndedAt          *time.Time `json:"ended_at"`
	TotalTimeSeconds *int       `json:"total_time_seconds"`
	PercentAtStart   *float64   `json:"percent_at_start"`
	PercentAtEnd     *float64   `json:"percent_at_end"`
	PageAtStart      *int       `json:"page_at_start"`
	PageAtEnd        *int       `json:"page_at_end"`
}

// SessionListResponse is the paginated response from GET /books/api/v1/sessions.
type SessionListResponse struct {
	Results []Session `json:"results"`
	Next    *string   `json:"next"`
}

// APIErrorResponse models the structured error returned by Readwise Books API v1.
type APIErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}
