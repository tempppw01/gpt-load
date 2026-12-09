package migrations

import (
	"fmt"
	"gorm.io/gorm"
)

const ID0032 = "0032_request_log_attempt_proxy"

type requestLogAttemptProxy0032 struct {
	ProxyMode    string `gorm:"column:proxy_mode;type:varchar(16);not null;default:''"`
	ProxySource  string `gorm:"column:proxy_source;type:varchar(16);not null;default:''"`
	ProxyDisplay string `gorm:"column:proxy_display;type:varchar(512);not null;default:''"`
}

func (requestLogAttemptProxy0032) TableName() string { return "request_log_attempts" }

func Up0032(db *gorm.DB) error {
	if err := ValidateRecoverable0032(db); err != nil {
		return err
	}
	model := &requestLogAttemptProxy0032{}
	for _, column := range []string{"ProxyMode", "ProxySource", "ProxyDisplay"} {
		if !db.Migrator().HasColumn(model, column) {
			if err := db.Migrator().AddColumn(model, column); err != nil {
				return fmt.Errorf("add request log attempt proxy column %s: %w", column, err)
			}
		}
	}
	return Validate0032(db)
}

func ValidateRecoverable0032(db *gorm.DB) error {
	if !db.Migrator().HasTable(&requestLogAttemptProxy0032{}) {
		return fmt.Errorf("request log attempt proxy: request_log_attempts table is missing")
	}
	return nil
}

func Validate0032(db *gorm.DB) error {
	model := &requestLogAttemptProxy0032{}
	for _, column := range []string{"ProxyMode", "ProxySource", "ProxyDisplay"} {
		if !db.Migrator().HasColumn(model, column) {
			return fmt.Errorf("request log attempt proxy column %s is missing", column)
		}
	}
	return nil
}
