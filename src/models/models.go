package models

import (
	"time"
)

type ShuttleRoute struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Status      string    `gorm:"size:20;default:'draft'" json:"status"`
	Responsible string    `gorm:"size:50" json:"responsible"`
	StartTime   string    `gorm:"size:10" json:"start_time"`
	EndTime     string    `gorm:"size:10" json:"end_time"`
	RouteDesc   string    `gorm:"type:text" json:"route_desc"`
	BatchID     uint      `gorm:"index" json:"batch_id"`
	Remarks     string    `gorm:"type:text" json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ShuttleRoute) TableName() string {
	return "shuttle_routes"
}

type WaitingStation struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Status       string    `gorm:"size:20;default:'draft'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	Location     string    `gorm:"size:200" json:"location"`
	Sequence     int       `gorm:"default:0" json:"sequence"`
	RouteID      uint      `gorm:"index" json:"route_id"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (WaitingStation) TableName() string {
	return "waiting_stations"
}

type VehicleCapacity struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	VehicleType  string    `gorm:"size:50;not null" json:"vehicle_type"`
	Capacity     int       `gorm:"not null" json:"capacity"`
	Status       string    `gorm:"size:20;default:'active'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (VehicleCapacity) TableName() string {
	return "vehicle_capacities"
}

type QueueCount struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	StationID    uint      `gorm:"index;not null" json:"station_id"`
	Count        int       `gorm:"not null" json:"count"`
	RecordedAt   time.Time `gorm:"index" json:"recorded_at"`
	Status       string    `gorm:"size:20;default:'recorded'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (QueueCount) TableName() string {
	return "queue_counts"
}

type TemporaryVehicle struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	RouteID      uint      `gorm:"index" json:"route_id"`
	StationID    uint      `gorm:"index" json:"station_id"`
	VehicleID    uint      `gorm:"index" json:"vehicle_id"`
	DepartureTime string   `gorm:"size:20" json:"departure_time"`
	Capacity     int       `json:"capacity"`
	Status       string    `gorm:"size:20;default:'pending'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (TemporaryVehicle) TableName() string {
	return "temporary_vehicles"
}

type DepartureTime struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RouteID      uint      `gorm:"index;not null" json:"route_id"`
	DepartureTime string   `gorm:"size:20;not null" json:"departure_time"`
	Sequence     int       `gorm:"default:0" json:"sequence"`
	Status       string    `gorm:"size:20;default:'active'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (DepartureTime) TableName() string {
	return "departure_times"
}

type RideFeedback struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RouteID      uint      `gorm:"index" json:"route_id"`
	StationID    uint      `gorm:"index" json:"station_id"`
	FeedbackType string    `gorm:"size:50" json:"feedback_type"`
	Content      string    `gorm:"type:text" json:"content"`
	Status       string    `gorm:"size:20;default:'pending'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (RideFeedback) TableName() string {
	return "ride_feedbacks"
}

type StatusTransition struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID     uint      `gorm:"index;not null" json:"entity_id"`
	FromStatus   string    `gorm:"size:20" json:"from_status"`
	ToStatus     string    `gorm:"size:20;not null" json:"to_status"`
	Operator     string    `gorm:"size:50" json:"operator"`
	Reason       string    `gorm:"type:text" json:"reason"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	CreatedAt    time.Time `json:"created_at"`
}

func (StatusTransition) TableName() string {
	return "status_transitions"
}

type RuleConfig struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RuleCode     string    `gorm:"size:50;uniqueIndex;not null" json:"rule_code"`
	RuleName     string    `gorm:"size:100;not null" json:"rule_name"`
	RuleType     string    `gorm:"size:50" json:"rule_type"`
	RuleValue    string    `gorm:"type:text" json:"rule_value"`
	Status       string    `gorm:"size:20;default:'active'" json:"status"`
	Responsible  string    `gorm:"size:50" json:"responsible"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (RuleConfig) TableName() string {
	return "rule_configs"
}

type ExceptionEvent struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ExceptionType string   `gorm:"size:50;not null" json:"exception_type"`
	EntityType   string    `gorm:"size:50" json:"entity_type"`
	EntityID     uint      `gorm:"index" json:"entity_id"`
	TriggerField string    `gorm:"size:100" json:"trigger_field"`
	Threshold    string    `gorm:"size:50" json:"threshold"`
	ActualValue  string    `gorm:"size:50" json:"actual_value"`
	Status       string    `gorm:"size:20;default:'pending'" json:"status"`
	Handler      string    `gorm:"size:50" json:"handler"`
	HandleLimit  time.Time `json:"handle_limit"`
	HandleResult string    `gorm:"type:text" json:"handle_result"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ExceptionEvent) TableName() string {
	return "exception_events"
}

type AuditLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID     uint      `gorm:"index" json:"entity_id"`
	Action       string    `gorm:"size:50;not null" json:"action"`
	Operator     string    `gorm:"size:50" json:"operator"`
	OldValue     string    `gorm:"type:text" json:"old_value"`
	NewValue     string    `gorm:"type:text" json:"new_value"`
	IPAddress    string    `gorm:"size:50" json:"ip_address"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	CreatedAt    time.Time `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

type QueueSnapshot struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	StationID    uint      `gorm:"index;not null" json:"station_id"`
	QueueCount   int       `gorm:"not null" json:"queue_count"`
	SnapshotTime time.Time `gorm:"index" json:"snapshot_time"`
	BatchID      uint      `gorm:"index" json:"batch_id"`
	CreatedAt    time.Time `json:"created_at"`
}

func (QueueSnapshot) TableName() string {
	return "queue_snapshots"
}
