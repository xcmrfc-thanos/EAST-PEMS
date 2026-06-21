package version

import (
	"github.com/go-admin-team/go-admin-core/sdk/config"
	"runtime"

	"east-pems/app/project/models"
	"east-pems/cmd/migrate/migration"
	common "east-pems/common/models"

	"gorm.io/gorm"
)

func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1781914115746Project)
}

func _1781914115746Project(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if config.DatabaseConfig.Driver == "mysql" {
			tx = tx.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
		}
		if err := tx.Migrator().AutoMigrate(
			new(models.Project),
			new(models.Contract),
			new(models.Payment),
			new(models.Attachment),
		); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}
