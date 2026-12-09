package constants

type ContextKey string

type Realm string

const (
	USER            Realm = "user"
	SUPER_ADMIN     Realm = "SUPER_ADMIN"
	ADMIN           Realm = "ADMIN"
	CONTROLLER      Realm = "CONTROLLER"
	COMPANY_USER    Realm = "COMPANY_USER"
	INDIVIDUAL_USER Realm = "INDIVIDUAL_USER"
)

type OTPStatus string

const (
	OTPStatusPending OTPStatus = "pending"
	OTPStatusUsed    OTPStatus = "used"
	OTPStatusExpired OTPStatus = "expired"
)

type FilterParam struct {
	Page    int                    `json:"page"`
	PerPage int                    `json:"per_page"`
	Filter  map[string]interface{} `json:"filter"`
	Search  string                 `json:"search"`
}

type PaginationMeta struct {
	TotalDocs     int64 `json:"total_docs"`
	Limit         int   `json:"limit"`
	TotalPages    int   `json:"total_pages"`
	Page          int   `json:"page"`
	PagingCounter int   `json:"paging_counter"`
	HasPrevPage   bool  `json:"has_prev_page"`
	HasNextPage   bool  `json:"has_next_page"`
	PrevPage      *int  `json:"prev_page,omitempty"`
	NextPage      *int  `json:"next_page,omitempty"`
}

type PaginatedResponse[T any] struct {
	Data T              `json:"docs"`
	Meta PaginationMeta `json:"meta"`
}
