package constants

// --- Context Keys ---

const (
	authData = "auth_data"
)

func AuthDataKey() string {
	return authData
}

// --- Collection Names ---

const (
	COLLECTION_USERS          = "users"
	COLLECTION_RECORDS        = "records"
	COLLECTION_REFRESH_TOKENS = "refresh_tokens"
)

// --- Header Constants ---

const (
	AUTHORIZATION_HEADER = "Authorization"
	BEARER_PREFIX        = "Bearer "
)

// --- Param Constants ---

const (
	ID_PARAM = "id"
)

// --- Pagination ---

const (
	DEFAULT_PAGE     = 1
	DEFAULT_PER_PAGE = 20
	MAX_PER_PAGE     = 100
)

// --- Sort ---

const (
	SORT_ASC  = "asc"
	SORT_DESC = "desc"

	SORT_BY_DATE       = "date"
	SORT_BY_AMOUNT     = "amount"
	SORT_BY_CREATED_AT = "created_at"
)

// --- Environment ---

const (
	ENV_PROD  = "production"
	ENV_DEV   = "development"
	ENV_LOCAL = "local"
)

// --- Date Format ---

const (
	DATE_FORMAT = "2006-01-02"
)

// --- Rate Limit ---

const (
	RATE_LIMIT_PREFIX = "rl:"
)

// --- Token ---

const (
	TOKEN_TYPE_BEARER = "Bearer"
)

// --- Dashboard ---

const (
	DASHBOARD_RECENT_LIMIT = 10
	DASHBOARD_TREND_MONTHS = 12
)

// --- Cache Keys ---

const (
	CACHE_KEY_DASHBOARD_SUMMARY = "dashboard:summary"
	CACHE_KEY_DASHBOARD_TRENDS  = "dashboard:trends"
	CACHE_KEY_CATEGORY_PREFIX   = "dashboard:category:" // append record type or "all"
	CACHE_KEY_RECENT_ACTIVITY   = "dashboard:recent"
)

// --- Status ---

type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
	StatusDeleted  Status = "DELETED"
)

func (s Status) String() string {
	return string(s)
}

// --- Role ---

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleAnalyst Role = "analyst"
	RoleViewer  Role = "viewer"
)

func (r Role) String() string {
	return string(r)
}

// --- Record Type ---

type RecordType string

const (
	RecordTypeIncome  RecordType = "income"
	RecordTypeExpense RecordType = "expense"
)

func (r RecordType) String() string {
	return string(r)
}

// --- Record Category ---

type RecordCategory string

const (
	CategorySalary        RecordCategory = "salary"
	CategoryInvestment    RecordCategory = "investment"
	CategoryFreelance     RecordCategory = "freelance"
	CategoryBusiness      RecordCategory = "business"
	CategoryRental        RecordCategory = "rental"
	CategoryFood          RecordCategory = "food"
	CategoryTransport     RecordCategory = "transport"
	CategoryUtilities     RecordCategory = "utilities"
	CategoryEntertainment RecordCategory = "entertainment"
	CategoryHealthcare    RecordCategory = "healthcare"
	CategoryEducation     RecordCategory = "education"
	CategoryShopping      RecordCategory = "shopping"
	CategoryTravel        RecordCategory = "travel"
	CategoryInsurance     RecordCategory = "insurance"
	CategoryTax           RecordCategory = "tax"
	CategorySubscription  RecordCategory = "subscription"
	CategoryMiscellaneous RecordCategory = "miscellaneous"
)

func (c RecordCategory) String() string {
	return string(c)
}

// --- Validation Sets ---

var ValidCategories = map[RecordCategory]struct{}{
	CategorySalary:        {},
	CategoryInvestment:    {},
	CategoryFreelance:     {},
	CategoryBusiness:      {},
	CategoryRental:        {},
	CategoryFood:          {},
	CategoryTransport:     {},
	CategoryUtilities:     {},
	CategoryEntertainment: {},
	CategoryHealthcare:    {},
	CategoryEducation:     {},
	CategoryShopping:      {},
	CategoryTravel:        {},
	CategoryInsurance:     {},
	CategoryTax:           {},
	CategorySubscription:  {},
	CategoryMiscellaneous: {},
}
