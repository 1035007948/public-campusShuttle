package schemas

import "time"

type ShuttleRouteCreateDTO struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	RouteDesc   string `json:"route_desc"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type ShuttleRouteUpdateDTO struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	RouteDesc   string `json:"route_desc"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type ShuttleRouteResponse struct {
	ID          uint      `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	Responsible string    `json:"responsible"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	RouteDesc   string    `json:"route_desc"`
	BatchID     uint      `json:"batch_id"`
	Remarks     string    `json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WaitingStationCreateDTO struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	Location    string `json:"location"`
	Sequence    int    `json:"sequence"`
	RouteID     uint   `json:"route_id" binding:"required"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type WaitingStationUpdateDTO struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	Location    string `json:"location"`
	Sequence    int    `json:"sequence"`
	RouteID     uint   `json:"route_id"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type WaitingStationResponse struct {
	ID           uint      `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	Responsible  string    `json:"responsible"`
	Location     string    `json:"location"`
	Sequence     int       `json:"sequence"`
	RouteID      uint      `json:"route_id"`
	BatchID      uint      `json:"batch_id"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type VehicleCapacityCreateDTO struct {
	Code        string `json:"code" binding:"required"`
	VehicleType string `json:"vehicle_type" binding:"required"`
	Capacity    int    `json:"capacity" binding:"required"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type VehicleCapacityUpdateDTO struct {
	VehicleType string `json:"vehicle_type"`
	Capacity    int    `json:"capacity"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type VehicleCapacityResponse struct {
	ID           uint      `json:"id"`
	Code         string    `json:"code"`
	VehicleType  string    `json:"vehicle_type"`
	Capacity     int       `json:"capacity"`
	Status       string    `json:"status"`
	Responsible  string    `json:"responsible"`
	BatchID      uint      `json:"batch_id"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type QueueCountCreateDTO struct {
	StationID   uint      `json:"station_id" binding:"required"`
	Count       int       `json:"count" binding:"required"`
	RecordedAt  time.Time `json:"recorded_at"`
	Status      string    `json:"status"`
	Responsible string    `json:"responsible"`
	BatchID     uint      `json:"batch_id"`
	Remarks     string    `json:"remarks"`
}

type QueueCountUpdateDTO struct {
	Count       int       `json:"count"`
	RecordedAt  time.Time `json:"recorded_at"`
	Status      string    `json:"status"`
	Responsible string    `json:"responsible"`
	BatchID     uint      `json:"batch_id"`
	Remarks     string    `json:"remarks"`
}

type QueueCountResponse struct {
	ID           uint      `json:"id"`
	StationID    uint      `json:"station_id"`
	Count        int       `json:"count"`
	RecordedAt   time.Time `json:"recorded_at"`
	Status       string    `json:"status"`
	Responsible  string    `json:"responsible"`
	BatchID      uint      `json:"batch_id"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type TemporaryVehicleCreateDTO struct {
	Code           string `json:"code" binding:"required"`
	RouteID        uint   `json:"route_id" binding:"required"`
	StationID      uint   `json:"station_id" binding:"required"`
	VehicleID      uint   `json:"vehicle_id" binding:"required"`
	DepartureTime  string `json:"departure_time" binding:"required"`
	Capacity       int    `json:"capacity" binding:"required"`
	Status         string `json:"status"`
	Responsible    string `json:"responsible"`
	BatchID        uint   `json:"batch_id"`
	Remarks        string `json:"remarks"`
}

type TemporaryVehicleUpdateDTO struct {
	RouteID        uint   `json:"route_id"`
	StationID      uint   `json:"station_id"`
	VehicleID      uint   `json:"vehicle_id"`
	DepartureTime  string `json:"departure_time"`
	Capacity       int    `json:"capacity"`
	Status         string `json:"status"`
	Responsible    string `json:"responsible"`
	BatchID        uint   `json:"batch_id"`
	Remarks        string `json:"remarks"`
}

type TemporaryVehicleResponse struct {
	ID             uint      `json:"id"`
	Code           string    `json:"code"`
	RouteID        uint      `json:"route_id"`
	StationID      uint      `json:"station_id"`
	VehicleID      uint      `json:"vehicle_id"`
	DepartureTime  string    `json:"departure_time"`
	Capacity       int       `json:"capacity"`
	Status         string    `json:"status"`
	Responsible    string    `json:"responsible"`
	BatchID        uint      `json:"batch_id"`
	Remarks        string    `json:"remarks"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DepartureTimeCreateDTO struct {
	RouteID       uint   `json:"route_id" binding:"required"`
	DepartureTime string `json:"departure_time" binding:"required"`
	Sequence      int    `json:"sequence"`
	Status        string `json:"status"`
	Responsible   string `json:"responsible"`
	BatchID       uint   `json:"batch_id"`
	Remarks       string `json:"remarks"`
}

type DepartureTimeUpdateDTO struct {
	DepartureTime string `json:"departure_time"`
	Sequence      int    `json:"sequence"`
	Status        string `json:"status"`
	Responsible   string `json:"responsible"`
	BatchID       uint   `json:"batch_id"`
	Remarks       string `json:"remarks"`
}

type DepartureTimeResponse struct {
	ID             uint      `json:"id"`
	RouteID        uint      `json:"route_id"`
	DepartureTime  string    `json:"departure_time"`
	Sequence       int       `json:"sequence"`
	Status         string    `json:"status"`
	Responsible    string    `json:"responsible"`
	BatchID        uint      `json:"batch_id"`
	Remarks        string    `json:"remarks"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RideFeedbackCreateDTO struct {
	RouteID      uint   `json:"route_id" binding:"required"`
	StationID    uint   `json:"station_id" binding:"required"`
	FeedbackType string `json:"feedback_type" binding:"required"`
	Content      string `json:"content" binding:"required"`
	Status       string `json:"status"`
	Responsible  string `json:"responsible"`
	BatchID      uint   `json:"batch_id"`
	Remarks      string `json:"remarks"`
}

type RideFeedbackUpdateDTO struct {
	RouteID      uint   `json:"route_id"`
	StationID    uint   `json:"station_id"`
	FeedbackType string `json:"feedback_type"`
	Content      string `json:"content"`
	Status       string `json:"status"`
	Responsible  string `json:"responsible"`
	BatchID      uint   `json:"batch_id"`
	Remarks      string `json:"remarks"`
}

type RideFeedbackResponse struct {
	ID           uint      `json:"id"`
	RouteID      uint      `json:"route_id"`
	StationID    uint      `json:"station_id"`
	FeedbackType string    `json:"feedback_type"`
	Content      string    `json:"content"`
	Status       string    `json:"status"`
	Responsible  string    `json:"responsible"`
	BatchID      uint      `json:"batch_id"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type StatusTransitionCreateDTO struct {
	EntityType string `json:"entity_type" binding:"required"`
	EntityID   uint   `json:"entity_id" binding:"required"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status" binding:"required"`
	Operator   string `json:"operator"`
	Reason     string `json:"reason"`
	BatchID    uint   `json:"batch_id"`
}

type StatusTransitionResponse struct {
	ID         uint      `json:"id"`
	EntityType string    `json:"entity_type"`
	EntityID   uint      `json:"entity_id"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	Operator   string    `json:"operator"`
	Reason     string    `json:"reason"`
	BatchID    uint      `json:"batch_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type RuleConfigCreateDTO struct {
	RuleCode    string `json:"rule_code" binding:"required"`
	RuleName    string `json:"rule_name" binding:"required"`
	RuleType    string `json:"rule_type" binding:"required"`
	RuleValue   string `json:"rule_value" binding:"required"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type RuleConfigUpdateDTO struct {
	RuleName    string `json:"rule_name"`
	RuleType    string `json:"rule_type"`
	RuleValue   string `json:"rule_value"`
	Status      string `json:"status"`
	Responsible string `json:"responsible"`
	BatchID     uint   `json:"batch_id"`
	Remarks     string `json:"remarks"`
}

type RuleConfigResponse struct {
	ID           uint      `json:"id"`
	RuleCode     string    `json:"rule_code"`
	RuleName     string    `json:"rule_name"`
	RuleType     string    `json:"rule_type"`
	RuleValue    string    `json:"rule_value"`
	Status       string    `json:"status"`
	Responsible  string    `json:"responsible"`
	BatchID      uint      `json:"batch_id"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ExceptionEventCreateDTO struct {
	ExceptionType string    `json:"exception_type" binding:"required"`
	EntityType    string    `json:"entity_type"`
	EntityID      uint      `json:"entity_id"`
	TriggerField  string    `json:"trigger_field"`
	Threshold     string    `json:"threshold"`
	ActualValue   string    `json:"actual_value"`
	Status        string    `json:"status"`
	Handler       string    `json:"handler"`
	HandleLimit   time.Time `json:"handle_limit"`
	HandleResult  string    `json:"handle_result"`
	BatchID       uint      `json:"batch_id"`
	Remarks       string    `json:"remarks"`
}

type ExceptionEventUpdateDTO struct {
	ExceptionType string    `json:"exception_type"`
	EntityType    string    `json:"entity_type"`
	EntityID      uint      `json:"entity_id"`
	TriggerField  string    `json:"trigger_field"`
	Threshold     string    `json:"threshold"`
	ActualValue   string    `json:"actual_value"`
	Status        string    `json:"status"`
	Handler       string    `json:"handler"`
	HandleLimit   time.Time `json:"handle_limit"`
	HandleResult  string    `json:"handle_result"`
	BatchID       uint      `json:"batch_id"`
	Remarks       string    `json:"remarks"`
}

type ExceptionEventResponse struct {
	ID            uint      `json:"id"`
	ExceptionType string    `json:"exception_type"`
	EntityType    string    `json:"entity_type"`
	EntityID      uint      `json:"entity_id"`
	TriggerField  string    `json:"trigger_field"`
	Threshold     string    `json:"threshold"`
	ActualValue   string    `json:"actual_value"`
	Status        string    `json:"status"`
	Handler       string    `json:"handler"`
	HandleLimit   time.Time `json:"handle_limit"`
	HandleResult  string    `json:"handle_result"`
	BatchID       uint      `json:"batch_id"`
	Remarks       string    `json:"remarks"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type AuditLogResponse struct {
	ID         uint      `json:"id"`
	EntityType string    `json:"entity_type"`
	EntityID   uint      `json:"entity_id"`
	Action     string    `json:"action"`
	Operator   string    `json:"operator"`
	OldValue   string    `json:"old_value"`
	NewValue   string    `json:"new_value"`
	IPAddress  string    `json:"ip_address"`
	BatchID    uint      `json:"batch_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type QueueSnapshotResponse struct {
	ID           uint      `json:"id"`
	StationID    uint      `json:"station_id"`
	QueueCount   int       `json:"queue_count"`
	SnapshotTime time.Time `json:"snapshot_time"`
	BatchID      uint      `json:"batch_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type StationImportDTO struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Location    string `json:"location"`
	Sequence    int    `json:"sequence"`
	RouteID     uint   `json:"route_id" binding:"required"`
}

type StationImportResult struct {
	Index     int    `json:"index"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Valid     bool   `json:"valid"`
	ErrorMsg  string `json:"error_msg,omitempty"`
}

type StationImportBatchResult struct {
	TotalCount int                  `json:"total_count"`
	ValidCount int                  `json:"valid_count"`
	InvalidCount int                `json:"invalid_count"`
	Results    []StationImportResult `json:"results"`
}

type QueuePredictionDTO struct {
	RouteID      uint `json:"route_id" binding:"required"`
	StationID    uint `json:"station_id" binding:"required"`
	TargetHour   int  `json:"target_hour" binding:"required"`
}

type QueuePredictionResponse struct {
	StationID      uint    `json:"station_id"`
	PredictedCount int     `json:"predicted_count"`
	Confidence     float64 `json:"confidence"`
	BaseCount      int     `json:"base_count"`
	TrendFactor    float64 `json:"trend_factor"`
}

type AdditionalVehicleSuggestionDTO struct {
	RouteID     uint `json:"route_id" binding:"required"`
	StationID   uint `json:"station_id" binding:"required"`
	CurrentHour int  `json:"current_hour" binding:"required"`
}

type AdditionalVehicleSuggestionResponse struct {
	RouteID       uint    `json:"route_id"`
	StationID     uint    `json:"station_id"`
	SuggestedCount int     `json:"suggested_count"`
	Reason        string  `json:"reason"`
	Urgency       string  `json:"urgency"`
}

type QueueCapacityCheckDTO struct {
	StationID uint `json:"station_id" binding:"required"`
	Capacity  int  `json:"capacity" binding:"required"`
}

type QueueCapacityCheckResponse struct {
	StationID       uint  `json:"station_id"`
	CurrentQueue    int   `json:"current_queue"`
	Capacity        int   `json:"capacity"`
	IsOverCapacity  bool  `json:"is_over_capacity"`
	ExcessCount     int   `json:"excess_count"`
	ExceptionID     *uint `json:"exception_id,omitempty"`
}

type WaitingTimeStatDTO struct {
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	RouteID   uint   `json:"route_id"`
	BatchID   uint   `json:"batch_id"`
	Role      string `json:"role"`
}

type WaitingTimeStatResponse struct {
	Date         string  `json:"date"`
	RouteID      *uint   `json:"route_id,omitempty"`
	BatchID      *uint   `json:"batch_id,omitempty"`
	Role         string  `json:"role"`
	AvgWaitTime  float64 `json:"avg_wait_time"`
	TotalRecords int     `json:"total_records"`
}

type LoadRateStatDTO struct {
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	RouteID   uint   `json:"route_id"`
	BatchID   uint   `json:"batch_id"`
}

type LoadRateStatResponse struct {
	Date         string  `json:"date"`
	RouteID      *uint   `json:"route_id,omitempty"`
	BatchID      *uint   `json:"batch_id,omitempty"`
	AvgLoadRate  float64 `json:"avg_load_rate"`
	TotalRecords int     `json:"total_records"`
}

type StatusTransitionRequest struct {
	EntityType string `json:"entity_type" binding:"required"`
	EntityID   uint   `json:"entity_id" binding:"required"`
	ToStatus   string `json:"to_status" binding:"required"`
	Operator   string `json:"operator"`
	Reason     string `json:"reason"`
}

type BatchQueryDTO struct {
	IDs []uint `json:"ids"`
}
