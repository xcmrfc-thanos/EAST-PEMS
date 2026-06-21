package version

import (
	"fmt"
	"runtime"

	"github.com/go-admin-team/go-admin-core/sdk/config"
	"gorm.io/gorm"

	"east-pems/app/admin/models"
	"east-pems/cmd/migrate/migration"
	common "east-pems/common/models"
)

func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1781915300002ProjectAuditMenu)
}

func _1781915300002ProjectAuditMenu(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if config.DatabaseConfig.Driver == "mysql" {
			tx = tx.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
		}

		// 兼容已有数据库的菜单补丁。
		// 新库以 config/db.sql 为唯一初始化来源，这里保留一段时间用于老库增量补齐，
		// 等所有现有库升级完成后可以删除该 migration。
		menu := models.SysMenu{
			MenuId:     806,
			MenuName:   "ProjectAudit",
			Title:      "工程审计",
			Icon:       "IconSelectAll",
			Path:       "/project-audit",
			Paths:      "/0/806",
			MenuType:   "C",
			Permission: "",
			ParentId:   0,
			NoCache:    false,
			Breadcrumb: "",
			Component:  "/project/audit/index",
			Sort:       35,
			Visible:    "0",
			IsFrame:    "1",
		}

		var count int64
		if err := tx.Model(&models.SysMenu{}).Where("path = ?", menu.Path).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := tx.Create(&menu).Error; err != nil {
				return err
			}
			menu.Paths = fmt.Sprintf("/0/%d", menu.MenuId)
			if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", menu.MenuId).Update("paths", menu.Paths).Error; err != nil {
				return err
			}
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
