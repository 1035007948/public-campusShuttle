package constants

const (
	StatusDraft             = "draft"
	StatusPendingReview     = "pending_review"
	StatusPendingSupplement = "pending_supplement"
	StatusConfirmed         = "confirmed"
	StatusArchived          = "archived"
	StatusRejected          = "rejected"
	StatusActive            = "active"
	StatusInactive          = "inactive"
	StatusPending           = "pending"
	StatusHandled           = "handled"
	StatusCompleted         = "completed"
	StatusCancelled         = "cancelled"
	StatusRecorded          = "recorded"
)

const (
	EntityTypeShuttleRoute     = "shuttle_route"
	EntityTypeWaitingStation   = "waiting_station"
	EntityTypeVehicleCapacity  = "vehicle_capacity"
	EntityTypeQueueCount       = "queue_count"
	EntityTypeTemporaryVehicle = "temporary_vehicle"
	EntityTypeDepartureTime    = "departure_time"
	EntityTypeRideFeedback     = "ride_feedback"
	EntityTypeRuleConfig       = "rule_config"
	EntityTypeExceptionEvent   = "exception_event"
	EntityTypeQueueSnapshot    = "queue_snapshot"
)

const (
	ActionCreate   = "create"
	ActionUpdate   = "update"
	ActionDelete   = "delete"
	ActionImport   = "import"
	ActionExport   = "export"
	ActionStatusChange = "status_change"
)

const (
	FeedbackTypeCrowded   = "crowded"
	FeedbackTypeLongWait = "long_wait"
	FeedbackTypeDelay    = "delay"
	FeedbackTypeSafety   = "safety"
	FeedbackTypeComfort  = "comfort"
	FeedbackTypeSuggestion = "suggestion"
)

const (
	ExceptionTypeQueueOverCapacity = "QUEUE_OVER_CAPACITY"
	ExceptionTypeLongWaitTime      = "LONG_WAIT_TIME"
	ExceptionTypeVehicleDelay      = "VEHICLE_DELAY"
	ExceptionTypeStationCrowded   = "STATION_CROWDED"
)

const (
	RuleCodeQueueOverCapacity   = "QUEUE_OVER_CAPACITY"
	RuleCodeHistLoadRate        = "HIST_LOAD_RATE"
	RuleCodeWaitTimeAlert       = "WAIT_TIME_ALERT"
	RuleCodeExceptionHandleLimit = "EXCEPTION_HANDLE_LIMIT"
	RuleCodeSnapshotInterval    = "SNAPSHOT_INTERVAL"
	RuleCodeRushHourStart       = "RUSH_HOUR_START"
	RuleCodeRushHourEnd         = "RUSH_HOUR_END"
	RuleCodeEveningRushStart    = "EVENING_RUSH_START"
	RuleCodeEveningRushEnd      = "EVENING_RUSH_END"
	RuleCodeNightServiceStart   = "NIGHT_SERVICE_START"
)

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
)

const (
	DateFormat     = "2006-01-02"
	TimeFormat     = "15:04"
	DateTimeFormat = "2006-01-02 15:04:05"
)
