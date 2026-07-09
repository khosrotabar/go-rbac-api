package metrics

import (
	"time"

	"gorm.io/gorm"
)

const gormMetricsStartKey = "metrics:start_time"

func RegisterGORMCallbacks(db *gorm.DB) {
	_ = db.Callback().Create().Before("gorm:create").Register("metrics:before_create", beforeGORMOperation)
	_ = db.Callback().Create().After("gorm:create").Register("metrics:after_create", afterGORMOperation("create"))

	_ = db.Callback().Query().Before("gorm:query").Register("metrics:before_query", beforeGORMOperation)
	_ = db.Callback().Query().After("gorm:query").Register("metrics:after_query", afterGORMOperation("query"))

	_ = db.Callback().Update().Before("gorm:update").Register("metrics:before_update", beforeGORMOperation)
	_ = db.Callback().Update().After("gorm:update").Register("metrics:after_update", afterGORMOperation("update"))

	_ = db.Callback().Delete().Before("gorm:delete").Register("metrics:before_delete", beforeGORMOperation)
	_ = db.Callback().Delete().After("gorm:delete").Register("metrics:after_delete", afterGORMOperation("delete"))

	_ = db.Callback().Raw().Before("gorm:raw").Register("metrics:before_raw", beforeGORMOperation)
	_ = db.Callback().Raw().After("gorm:raw").Register("metrics:after_raw", afterGORMOperation("raw"))

	_ = db.Callback().Row().Before("gorm:row").Register("metrics:before_row", beforeGORMOperation)
	_ = db.Callback().Row().After("gorm:row").Register("metrics:after_row", afterGORMOperation("row"))
}

func beforeGORMOperation(tx *gorm.DB) {
	tx.InstanceSet(gormMetricsStartKey, time.Now())
}

func afterGORMOperation(operation string) func(*gorm.DB) {
	return func(tx *gorm.DB) {
		if !enabled {
			return
		}

		value, ok := tx.InstanceGet(gormMetricsStartKey)
		if !ok {
			return
		}

		start, ok := value.(time.Time)
		if !ok {
			return
		}

		status := "success"
		if tx.Error != nil {
			status = "error"
		}

		GORMQueriesTotal.WithLabelValues(operation, status).Inc()
		GORMQueryDurationSeconds.WithLabelValues(operation, status).Observe(time.Since(start).Seconds())
	}
}
