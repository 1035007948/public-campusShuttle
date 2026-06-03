package repository

type RepositoryFactory struct {
	ShuttleRouteRepo     func() interface{}
	WaitingStationRepo   func() interface{}
	VehicleCapacityRepo  func() interface{}
	QueueCountRepo       func() interface{}
	TemporaryVehicleRepo func() interface{}
	DepartureTimeRepo   func() interface{}
	RideFeedbackRepo    func() interface{}
	StatusTransitionRepo func() interface{}
	RuleConfigRepo      func() interface{}
	ExceptionEventRepo  func() interface{}
	AuditLogRepo        func() interface{}
	QueueSnapshotRepo   func() interface{}
	BatchRepo           func() interface{}
	VehicleRepo         func() interface{}
	DriverRepo          func() interface{}
}

func NewRepositoryFactory() *RepositoryFactory {
	return &RepositoryFactory{}
}

func (f *RepositoryFactory) CreateRouteRepo() interface{} {
	return f.ShuttleRouteRepo()
}

func (f *RepositoryFactory) CreateStationRepo() interface{} {
	return f.WaitingStationRepo()
}
