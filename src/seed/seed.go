package seed

import (
	"shuttle-bus-management/src/models"
	"time"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	seedRoutes(db)
	seedStations(db)
	seedVehicleCapacities(db)
	seedQueueCounts(db)
	seedTemporaryVehicles(db)
	seedDepartureTimes(db)
	seedRideFeedbacks(db)
	seedRuleConfigs(db)
	seedExceptionEvents(db)
	
	return nil
}

func seedRoutes(db *gorm.DB) {
	routes := []models.ShuttleRoute{
		{Code: "R001", Name: "东校区-西校区主线", Status: "confirmed", Responsible: "张明", StartTime: "07:00", EndTime: "21:00", RouteDesc: "连接东校区宿舍楼到西校区教学楼", BatchID: 1, Remarks: "高峰期每5分钟一班"},
		{Code: "R002", Name: "南校区-图书馆线", Status: "confirmed", Responsible: "李华", StartTime: "06:30", EndTime: "22:00", RouteDesc: "南校区生活区到图书馆", BatchID: 1, Remarks: "覆盖食堂和宿舍区"},
		{Code: "R003", Name: "北校区-体育馆线", Status: "draft", Responsible: "王芳", StartTime: "08:00", EndTime: "18:00", RouteDesc: "北校区到体育馆", BatchID: 1, Remarks: "只在有课期间运行"},
		{Code: "R004", Name: "教职工通勤线", Status: "confirmed", Responsible: "刘强", StartTime: "07:30", EndTime: "19:00", RouteDesc: "教职工家属区到教学楼", BatchID: 2, Remarks: "凭工卡乘坐"},
		{Code: "R005", Name: "夜间安全线", Status: "confirmed", Responsible: "陈杰", StartTime: "21:00", EndTime: "23:30", RouteDesc: "夜间校园巡逻线", BatchID: 2, Remarks: "覆盖所有宿舍区"},
		{Code: "R006", Name: "实验楼-宿舍线", Status: "pending_review", Responsible: "赵敏", StartTime: "07:00", EndTime: "20:00", RouteDesc: "实验楼到各宿舍区", BatchID: 2, Remarks: "新开设线路"},
		{Code: "R007", Name: "食堂专线", Status: "archived", Responsible: "孙伟", StartTime: "11:00", EndTime: "13:00", RouteDesc: "教学楼到食堂", BatchID: 3, Remarks: "仅午餐时段"},
		{Code: "R008", Name: "周末游玩线", Status: "rejected", Responsible: "周琳", StartTime: "09:00", EndTime: "17:00", RouteDesc: "校园景点巡游", BatchID: 3, Remarks: "待审批"},
	}
	
	for _, route := range routes {
		db.FirstOrCreate(&route, models.ShuttleRoute{Code: route.Code})
	}
}

func seedStations(db *gorm.DB) {
	stations := []models.WaitingStation{
		{Code: "S001", Name: "东校区宿舍楼A", Status: "confirmed", Responsible: "张明", Location: "东经121.45,北纬31.23", Sequence: 1, RouteID: 1, BatchID: 1, Remarks: "男生宿舍"},
		{Code: "S002", Name: "东校区宿舍楼B", Status: "confirmed", Responsible: "张明", Location: "东经121.46,北纬31.24", Sequence: 2, RouteID: 1, BatchID: 1, Remarks: "女生宿舍"},
		{Code: "S003", Name: "东校区食堂", Status: "confirmed", Responsible: "李华", Location: "东经121.47,北纬31.25", Sequence: 3, RouteID: 1, BatchID: 1, Remarks: "人流密集"},
		{Code: "S004", Name: "西校区教学楼1号楼", Status: "confirmed", Responsible: "李华", Location: "东经121.48,北纬31.26", Sequence: 4, RouteID: 1, BatchID: 1, Remarks: "主要教学楼"},
		{Code: "S005", Name: "西校区教学楼2号楼", Status: "confirmed", Responsible: "李华", Location: "东经121.49,北纬31.27", Sequence: 5, RouteID: 1, BatchID: 1, Remarks: "实验教学楼"},
		{Code: "S006", Name: "西校区图书馆", Status: "confirmed", Responsible: "王芳", Location: "东经121.50,北纬31.28", Sequence: 1, RouteID: 2, BatchID: 1, Remarks: "学习高峰期拥挤"},
		{Code: "S007", Name: "南校区宿舍楼C", Status: "confirmed", Responsible: "王芳", Location: "东经121.44,北纬31.22", Sequence: 2, RouteID: 2, BatchID: 1, Remarks: "研究生宿舍"},
		{Code: "S008", Name: "南校区食堂", Status: "pending_supplement", Responsible: "刘强", Location: "东经121.43,北纬31.21", Sequence: 3, RouteID: 2, BatchID: 1, Remarks: "需补充位置信息"},
		{Code: "S009", Name: "北校区体育馆", Status: "draft", Responsible: "刘强", Location: "东经121.51,北纬31.29", Sequence: 1, RouteID: 3, BatchID: 1, Remarks: "新建站点"},
		{Code: "S010", Name: "北校区田径场", Status: "draft", Responsible: "陈杰", Location: "东经121.52,北纬31.30", Sequence: 2, RouteID: 3, BatchID: 1, Remarks: "晨练时段使用"},
		{Code: "S011", Name: "教职工家属区东门", Status: "confirmed", Responsible: "陈杰", Location: "东经121.42,北纬31.20", Sequence: 1, RouteID: 4, BatchID: 2, Remarks: "主要上车点"},
		{Code: "S012", Name: "教学楼A入口", Status: "confirmed", Responsible: "赵敏", Location: "东经121.53,北纬31.31", Sequence: 2, RouteID: 4, BatchID: 2, Remarks: "下车点"},
		{Code: "S013", Name: "夜间巡逻点1", Status: "confirmed", Responsible: "孙伟", Location: "东经121.45,北纬31.23", Sequence: 1, RouteID: 5, BatchID: 2, Remarks: "东宿舍区"},
		{Code: "S014", Name: "夜间巡逻点2", Status: "confirmed", Responsible: "孙伟", Location: "东经121.47,北纬31.25", Sequence: 2, RouteID: 5, BatchID: 2, Remarks: "食堂周边"},
		{Code: "S015", Name: "实验楼A", Status: "pending_review", Responsible: "周琳", Location: "东经121.54,北纬31.32", Sequence: 1, RouteID: 6, BatchID: 2, Remarks: "新建站点待审核"},
	}
	
	for _, station := range stations {
		db.FirstOrCreate(&station, models.WaitingStation{Code: station.Code})
	}
}

func seedVehicleCapacities(db *gorm.DB) {
	capacities := []models.VehicleCapacity{
		{Code: "VC001", VehicleType: "大型客车", Capacity: 45, Status: "active", Responsible: "张明", BatchID: 1, Remarks: "标准校车"},
		{Code: "VC002", VehicleType: "中型客车", Capacity: 25, Status: "active", Responsible: "李华", BatchID: 1, Remarks: "小型校车"},
		{Code: "VC003", VehicleType: "小型客车", Capacity: 14, Status: "active", Responsible: "王芳", BatchID: 1, Remarks: "商务车"},
		{Code: "VC004", VehicleType: "大型客车", Capacity: 50, Status: "active", Responsible: "刘强", BatchID: 2, Remarks: "新增铰接车"},
		{Code: "VC005", VehicleType: "中型客车", Capacity: 20, Status: "inactive", Responsible: "陈杰", BatchID: 2, Remarks: "维修中"},
		{Code: "VC006", VehicleType: "电动客车", Capacity: 30, Status: "active", Responsible: "赵敏", BatchID: 2, Remarks: "新能源车"},
	}
	
	for _, capacity := range capacities {
		db.FirstOrCreate(&capacity, models.VehicleCapacity{Code: capacity.Code})
	}
}

func seedQueueCounts(db *gorm.DB) {
	now := time.Now()
	queueCounts := []models.QueueCount{
		{StationID: 1, Count: 38, RecordedAt: now.Add(-10 * time.Minute), Status: "recorded", Responsible: "张明", BatchID: 1, Remarks: "早高峰"},
		{StationID: 1, Count: 25, RecordedAt: now.Add(-20 * time.Minute), Status: "recorded", Responsible: "张明", BatchID: 1, Remarks: "普通时段"},
		{StationID: 1, Count: 15, RecordedAt: now.Add(-30 * time.Minute), Status: "recorded", Responsible: "张明", BatchID: 1, Remarks: "平峰时段"},
		{StationID: 2, Count: 42, RecordedAt: now.Add(-5 * time.Minute), Status: "recorded", Responsible: "李华", BatchID: 1, Remarks: "女生宿舍高峰"},
		{StationID: 2, Count: 30, RecordedAt: now.Add(-15 * time.Minute), Status: "recorded", Responsible: "李华", BatchID: 1, Remarks: "中等客流"},
		{StationID: 3, Count: 55, RecordedAt: now.Add(-8 * time.Minute), Status: "recorded", Responsible: "王芳", BatchID: 1, Remarks: "食堂午高峰", BatchID: 1},
		{StationID: 3, Count: 28, RecordedAt: now.Add(-25 * time.Minute), Status: "recorded", Responsible: "王芳", BatchID: 1, Remarks: "错峰时段"},
		{StationID: 4, Count: 18, RecordedAt: now.Add(-12 * time.Minute), Status: "recorded", Responsible: "刘强", BatchID: 1, Remarks: "教学楼"},
		{StationID: 5, Count: 22, RecordedAt: now.Add(-18 * time.Minute), Status: "recorded", Responsible: "刘强", BatchID: 1, Remarks: "实验楼"},
		{StationID: 6, Count: 60, RecordedAt: now.Add(-3 * time.Minute), Status: "recorded", Responsible: "陈杰", BatchID: 1, Remarks: "图书馆闭馆前高峰"},
		{StationID: 7, Count: 35, RecordedAt: now.Add(-7 * time.Minute), Status: "recorded", Responsible: "赵敏", BatchID: 1, Remarks: "研究生宿舍"},
		{StationID: 8, Count: 45, RecordedAt: now.Add(-2 * time.Minute), Status: "recorded", Responsible: "孙伟", BatchID: 1, Remarks: "食堂排队"},
		{StationID: 9, Count: 12, RecordedAt: now.Add(-30 * time.Minute), Status: "recorded", Responsible: "周琳", BatchID: 1, Remarks: "早晨时段"},
		{StationID: 10, Count: 8, RecordedAt: now.Add(-40 * time.Minute), Status: "recorded", Responsible: "张明", BatchID: 1, Remarks: "晨练时段"},
		{StationID: 11, Count: 20, RecordedAt: now.Add(-15 * time.Minute), Status: "recorded", Responsible: "李华", BatchID: 2, Remarks: "教职工上车"},
		{StationID: 12, Count: 16, RecordedAt: now.Add(-22 * time.Minute), Status: "recorded", Responsible: "王芳", BatchID: 2, Remarks: "教学楼下车"},
		{StationID: 13, Count: 3, RecordedAt: now.Add(-60 * time.Minute), Status: "recorded", Responsible: "刘强", BatchID: 2, Remarks: "夜间巡逻"},
		{StationID: 14, Count: 5, RecordedAt: now.Add(-50 * time.Minute), Status: "recorded", Responsible: "陈杰", BatchID: 2, Remarks: "夜间巡逻"},
		{StationID: 15, Count: 28, RecordedAt: now.Add(-9 * time.Minute), Status: "recorded", Responsible: "赵敏", BatchID: 2, Remarks: "实验楼排队"},
	}
	
	for _, queue := range queueCounts {
		db.Create(&queue)
	}
}

func seedTemporaryVehicles(db *gorm.DB) {
	vehicles := []models.TemporaryVehicle{
		{Code: "TV001", RouteID: 1, StationID: 1, VehicleID: 1, DepartureTime: "07:30", Capacity: 45, Status: "completed", Responsible: "张明", BatchID: 1, Remarks: "临时加车"},
		{Code: "TV002", RouteID: 1, StationID: 2, VehicleID: 2, DepartureTime: "07:45", Capacity: 25, Status: "completed", Responsible: "李华", BatchID: 1, Remarks: "临时加车"},
		{Code: "TV003", RouteID: 2, StationID: 6, VehicleID: 1, DepartureTime: "12:00", Capacity: 45, Status: "completed", Responsible: "王芳", BatchID: 1, Remarks: "图书馆加车"},
		{Code: "TV004", RouteID: 1, StationID: 3, VehicleID: 4, DepartureTime: "12:15", Capacity: 50, Status: "pending", Responsible: "刘强", BatchID: 1, Remarks: "待发车"},
		{Code: "TV005", RouteID: 4, StationID: 11, VehicleID: 3, DepartureTime: "08:00", Capacity: 14, Status: "completed", Responsible: "陈杰", BatchID: 2, Remarks: "教职工专车"},
		{Code: "TV006", RouteID: 5, StationID: 13, VehicleID: 6, DepartureTime: "21:30", Capacity: 30, Status: "active", Responsible: "赵敏", BatchID: 2, Remarks: "夜间巡逻车"},
		{Code: "TV007", RouteID: 1, StationID: 1, VehicleID: 1, DepartureTime: "08:00", Capacity: 45, Status: "cancelled", Responsible: "孙伟", BatchID: 2, Remarks: "已取消"},
		{Code: "TV008", RouteID: 2, StationID: 7, VehicleID: 2, DepartureTime: "07:15", Capacity: 25, Status: "completed", Responsible: "周琳", BatchID: 1, Remarks: "早高峰加车"},
	}
	
	for _, vehicle := range vehicles {
		db.FirstOrCreate(&vehicle, models.TemporaryVehicle{Code: vehicle.Code})
	}
}

func seedDepartureTimes(db *gorm.DB) {
	departures := []models.DepartureTime{
		{RouteID: 1, DepartureTime: "07:00", Sequence: 1, Status: "active", Responsible: "张明", BatchID: 1},
		{RouteID: 1, DepartureTime: "07:15", Sequence: 2, Status: "active", Responsible: "张明", BatchID: 1},
		{RouteID: 1, DepartureTime: "07:30", Sequence: 3, Status: "active", Responsible: "张明", BatchID: 1},
		{RouteID: 1, DepartureTime: "07:45", Sequence: 4, Status: "active", Responsible: "张明", BatchID: 1},
		{RouteID: 1, DepartureTime: "08:00", Sequence: 5, Status: "active", Responsible: "张明", BatchID: 1},
		{RouteID: 2, DepartureTime: "06:30", Sequence: 1, Status: "active", Responsible: "李华", BatchID: 1},
		{RouteID: 2, DepartureTime: "07:00", Sequence: 2, Status: "active", Responsible: "李华", BatchID: 1},
		{RouteID: 2, DepartureTime: "07:30", Sequence: 3, Status: "active", Responsible: "李华", BatchID: 1},
		{RouteID: 4, DepartureTime: "07:30", Sequence: 1, Status: "active", Responsible: "刘强", BatchID: 2},
		{RouteID: 4, DepartureTime: "08:00", Sequence: 2, Status: "active", Responsible: "刘强", BatchID: 2},
		{RouteID: 5, DepartureTime: "21:00", Sequence: 1, Status: "active", Responsible: "陈杰", BatchID: 2},
		{RouteID: 5, DepartureTime: "21:30", Sequence: 2, Status: "active", Responsible: "陈杰", BatchID: 2},
		{RouteID: 5, DepartureTime: "22:00", Sequence: 3, Status: "active", Responsible: "陈杰", BatchID: 2},
		{RouteID: 5, DepartureTime: "22:30", Sequence: 4, Status: "active", Responsible: "陈杰", BatchID: 2},
		{RouteID: 5, DepartureTime: "23:00", Sequence: 5, Status: "active", Responsible: "陈杰", BatchID: 2},
	}
	
	for _, departure := range departures {
		db.FirstOrCreate(&departure, models.DepartureTime{RouteID: departure.RouteID, DepartureTime: departure.DepartureTime})
	}
}

func seedRideFeedbacks(db *gorm.DB) {
	feedbacks := []models.RideFeedback{
		{RouteID: 1, StationID: 1, FeedbackType: "crowded", Content: "车厢过于拥挤，建议增加车辆", Status: "handled", Responsible: "张明", BatchID: 1, Remarks: "已反馈给调度"},
		{RouteID: 1, StationID: 3, FeedbackType: "long_wait", Content: "等待时间过长，超过20分钟", Status: "pending", Responsible: "李华", BatchID: 1, Remarks: "待处理"},
		{RouteID: 2, StationID: 6, FeedbackType: "suggestion", Content: "建议在图书馆增设站点", Status: "pending", Responsible: "王芳", BatchID: 1, Remarks: "待调研"},
		{RouteID: 4, StationID: 11, FeedbackType: "comfort", Content: "车厢舒适度良好", Status: "archived", Responsible: "刘强", BatchID: 2, Remarks: "正面反馈"},
		{RouteID: 5, StationID: 13, FeedbackType: "safety", Content: "夜间行车安全", Status: "archived", Responsible: "陈杰", BatchID: 2, Remarks: "乘客满意"},
		{RouteID: 1, StationID: 2, FeedbackType: "delay", Content: "因交通拥堵导致晚点", Status: "handled", Responsible: "赵敏", BatchID: 1, Remarks: "不可抗力"},
		{RouteID: 2, StationID: 7, FeedbackType: "crowded", Content: "高峰期座位不足", Status: "pending", Responsible: "孙伟", BatchID: 1, Remarks: "待增加运力"},
		{RouteID: 3, StationID: 9, FeedbackType: "suggestion", Content: "建议延长运营时间", Status: "pending_supplement", Responsible: "周琳", BatchID: 1, Remarks: "需补充具体时间"},
	}
	
	for _, feedback := range feedbacks {
		db.Create(&feedback)
	}
}

func seedRuleConfigs(db *gorm.DB) {
	rules := []models.RuleConfig{
		{RuleCode: "QUEUE_OVER_CAPACITY", RuleName: "排队超容量阈值", RuleType: "threshold", RuleValue: "40", Status: "active", Responsible: "张明", BatchID: 1, Remarks: "超过此人数触发异常"},
		{RuleCode: "HIST_LOAD_RATE", RuleName: "历史满载率", RuleType: "percentage", RuleValue: "0.85", Status: "active", Responsible: "李华", BatchID: 1, Remarks: "用于计算加车建议"},
		{RuleCode: "WAIT_TIME_ALERT", RuleName: "候车时间预警", RuleType: "time", RuleValue: "15", Status: "active", Responsible: "王芳", BatchID: 1, Remarks: "分钟"},
		{RuleCode: "EXCEPTION_HANDLE_LIMIT", RuleName: "异常处理时限", RuleType: "time", RuleValue: "30", Status: "active", Responsible: "刘强", BatchID: 1, Remarks: "分钟"},
		{RuleCode: "SNAPSHOT_INTERVAL", RuleName: "快照间隔", RuleType: "time", RuleValue: "10", Status: "active", Responsible: "陈杰", BatchID: 1, Remarks: "分钟"},
		{RuleCode: "RUSH_HOUR_START", RuleName: "早高峰开始", RuleType: "time", RuleValue: "07:00", Status: "active", Responsible: "赵敏", BatchID: 2, Remarks: "HH:MM格式"},
		{RuleCode: "RUSH_HOUR_END", RuleName: "早高峰结束", RuleType: "time", RuleValue: "09:00", Status: "active", Responsible: "赵敏", BatchID: 2, Remarks: "HH:MM格式"},
		{RuleCode: "EVENING_RUSH_START", RuleName: "晚高峰开始", RuleType: "time", RuleValue: "17:00", Status: "active", Responsible: "孙伟", BatchID: 2, Remarks: "HH:MM格式"},
		{RuleCode: "EVENING_RUSH_END", RuleName: "晚高峰结束", RuleType: "time", RuleValue: "19:00", Status: "active", Responsible: "孙伟", BatchID: 2, Remarks: "HH:MM格式"},
		{RuleCode: "NIGHT_SERVICE_START", RuleName: "夜间服务开始", RuleType: "time", RuleValue: "21:00", Status: "inactive", Responsible: "周琳", BatchID: 2, Remarks: "HH:MM格式"},
	}
	
	for _, rule := range rules {
		db.FirstOrCreate(&rule, models.RuleConfig{RuleCode: rule.RuleCode})
	}
}

func seedExceptionEvents(db *gorm.DB) {
	now := time.Now()
	exceptions := []models.ExceptionEvent{
		{ExceptionType: "QUEUE_OVER_CAPACITY", EntityType: "waiting_station", EntityID: 1, TriggerField: "count", Threshold: "40", ActualValue: "55", Status: "pending", HandleLimit: now.Add(20 * time.Minute), BatchID: 1, Remarks: "食堂前排队超限"},
		{ExceptionType: "QUEUE_OVER_CAPACITY", EntityType: "waiting_station", EntityID: 3, TriggerField: "count", Threshold: "40", ActualValue: "55", Status: "handled", Handler: "张明", HandleLimit: now.Add(-10 * time.Minute), HandleResult: "已安排临时加车", BatchID: 1, Remarks: "已处理"},
		{ExceptionType: "LONG_WAIT_TIME", EntityType: "waiting_station", EntityID: 6, TriggerField: "wait_time", Threshold: "15", ActualValue: "25", Status: "pending", HandleLimit: now.Add(15 * time.Minute), BatchID: 1, Remarks: "图书馆等待时间过长"},
		{ExceptionType: "VEHICLE_DELAY", EntityType: "shuttle_route", EntityID: 1, TriggerField: "delay_minutes", Threshold: "10", ActualValue: "18", Status: "handled", Handler: "李华", HandleLimit: now.Add(-30 * time.Minute), HandleResult: "已通知乘客", BatchID: 1, Remarks: "交通拥堵导致"},
		{ExceptionType: "STATION_CROWDED", EntityType: "waiting_station", EntityID: 8, TriggerField: "density", Threshold: "high", ActualValue: "very_high", Status: "pending", HandleLimit: now.Add(25 * time.Minute), BatchID: 1, Remarks: "食堂站点拥挤"},
	}
	
	for _, exception := range exceptions {
		db.Create(&exception)
	}
}
