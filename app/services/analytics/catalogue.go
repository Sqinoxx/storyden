package analytics

type aggregate string

const (
	aggregateSum      aggregate = "sum"
	aggregateAverage  aggregate = "average"
	aggregateMax      aggregate = "max"
	aggregateLast     aggregate = "last"
	aggregateDistinct aggregate = "distinct"
)

// origin tells since when a metric is known. All metrics of one origin start
// together, so a day without a value counts as zero instead of unknown.
type origin int

const (
	originHistory origin = iota
	originUsage
	originActivity
	originSnapshot
)

type metricSpec struct {
	aggregate aggregate
	origin    origin
	segmented bool
	hourly    bool
}

const metricActiveMembers = "active_members"

var catalogue = map[string]metricSpec{
	metricSignup:        {aggregateSum, originHistory, true, true},
	metricLogin:         {aggregateSum, originHistory, true, true},
	metricThread:        {aggregateSum, originHistory, true, true},
	metricReply:         {aggregateSum, originHistory, true, true},
	metricContributor:   {aggregateAverage, originHistory, true, false},
	"like":              {aggregateSum, originHistory, true, true},
	"react":             {aggregateSum, originHistory, true, true},
	"upload":            {aggregateSum, originHistory, true, true},
	"library_page":      {aggregateSum, originHistory, true, true},
	"library_edit":      {aggregateSum, originHistory, true, true},
	"follow":            {aggregateSum, originHistory, true, true},
	"invitation":        {aggregateSum, originHistory, false, true},
	"notification":      {aggregateSum, originHistory, false, true},
	"push_subscription": {aggregateSum, originHistory, true, true},
	"email":             {aggregateSum, originHistory, false, true},
	"report":            {aggregateSum, originHistory, false, true},
	"feedback":          {aggregateSum, originHistory, false, true},
	"moderation":        {aggregateSum, originHistory, false, true},
	"access_request":    {aggregateSum, originHistory, true, true},
	"exam_protocol":     {aggregateSum, originHistory, false, true},
	"listing":           {aggregateSum, originHistory, true, true},
	"listing_sold":      {aggregateSum, originHistory, true, true},
	"listing_offer":     {aggregateSum, originHistory, true, true},
	"listing_favourite": {aggregateSum, originHistory, true, true},

	metricActiveMembers: {aggregateDistinct, originActivity, true, false},
	metricActive:        {aggregateAverage, originActivity, true, false},
	metricActiveWeek:    {aggregateLast, originActivity, true, false},
	metricActiveMonth:   {aggregateLast, originActivity, true, false},

	metricMembers: {aggregateLast, originSnapshot, true, false},
	metricTotal:   {aggregateLast, originSnapshot, false, false},

	"visit":             {aggregateSum, originUsage, true, true},
	"page_view":         {aggregateSum, originUsage, true, true},
	"page_time":         {aggregateSum, originUsage, true, true},
	"page_reader":       {aggregateSum, originUsage, false, false},
	"page_exit":         {aggregateSum, originUsage, false, false},
	"not_found":         {aggregateSum, originUsage, false, false},
	"outbound":          {aggregateSum, originUsage, false, false},
	"file_preview":      {aggregateSum, originUsage, true, true},
	"file_download":     {aggregateSum, originUsage, true, true},
	"search":            {aggregateSum, originUsage, true, true},
	"search_empty":      {aggregateSum, originUsage, false, true},
	"vital":             {aggregateSum, originUsage, false, false},
	"online_peak":       {aggregateMax, originUsage, false, true},
	"push_open":         {aggregateSum, originUsage, false, true},
	"push_sent":         {aggregateSum, originUsage, false, true},
	"push_failed":       {aggregateSum, originUsage, false, true},
	"notification_read": {aggregateSum, originUsage, false, true},
	"login_method":      {aggregateSum, originUsage, false, true},
	"login_failed":      {aggregateSum, originUsage, false, true},
	"login_locked":      {aggregateSum, originUsage, false, true},
	"ai":                {aggregateSum, originUsage, false, true},
	"ai_failed":         {aggregateSum, originUsage, false, true},
	"ai_busy":           {aggregateSum, originUsage, false, true},
	"ai_cancelled":      {aggregateSum, originUsage, false, true},
}
