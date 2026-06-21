package version

import (
	"runtime"

	"github.com/go-admin-team/go-admin-core/sdk/config"
	"gorm.io/gorm"

	"east-pems/app/admin/models"
	"east-pems/cmd/migrate/migration"
	common "east-pems/common/models"
)

func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1781915300003ProjectMenuIconSort)
}

func _1781915300003ProjectMenuIconSort(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if config.DatabaseConfig.Driver == "mysql" {
			tx = tx.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
		}

		updates := map[int]struct {
			Icon string
			Sort int
		}{
			801: {Icon: "IconSelectAll", Sort: 31},
			802: {Icon: "IconSelectAll", Sort: 32},
			803: {Icon: "IconSelectAll", Sort: 33},
			804: {Icon: "IconSelectAll", Sort: 34},
			806: {Icon: "IconSelectAll", Sort: 35},
			805: {Icon: "IconSelectAll", Sort: 36},
		}

		for menuID, value := range updates {
			if err := tx.Model(&models.SysMenu{}).
				Where("menu_id = ?", menuID).
				Updates(map[string]interface{}{
					"icon": value.Icon,
					"sort": value.Sort,
				}).Error; err != nil {
				return err
			}
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
