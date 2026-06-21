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
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1781915299999ProjectMenu)
}

func _1781915299999ProjectMenu(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if config.DatabaseConfig.Driver == "mysql" {
			tx = tx.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
		}

		menus := []models.SysMenu{
			{
				MenuId:     801,
				MenuName:   "ProjectDashboard",
				Title:      "工程看板",
				Icon:       "IconSelectAll",
				Path:       "/project-dashboard",
				Paths:      "/0/801",
				MenuType:   "C",
				Permission: "",
				ParentId:   0,
				NoCache:    false,
				Breadcrumb: "",
				Component:  "/project/dashboard/index",
				Sort:       31,
				Visible:    "0",
				IsFrame:    "1",
			},
			{
				MenuId:     802,
				MenuName:   "ProjectArchive",
				Title:      "工程档案",
				Icon:       "IconSelectAll",
				Path:       "/project-archive",
				Paths:      "/0/802",
				MenuType:   "C",
				Permission: "",
				ParentId:   0,
				NoCache:    false,
				Breadcrumb: "",
				Component:  "/project/project/index",
				Sort:       32,
				Visible:    "0",
				IsFrame:    "1",
			},
			{
				MenuId:     803,
				MenuName:   "ProjectContract",
				Title:      "合同管理",
				Icon:       "IconSelectAll",
				Path:       "/project-contract",
				Paths:      "/0/803",
				MenuType:   "C",
				Permission: "",
				ParentId:   0,
				NoCache:    false,
				Breadcrumb: "",
				Component:  "/project/contract/index",
				Sort:       33,
				Visible:    "0",
				IsFrame:    "1",
			},
			{
				MenuId:     804,
				MenuName:   "ProjectPayment",
				Title:      "支付记录",
				Icon:       "IconSelectAll",
				Path:       "/project-payment",
				Paths:      "/0/804",
				MenuType:   "C",
				Permission: "",
				ParentId:   0,
				NoCache:    false,
				Breadcrumb: "",
				Component:  "/project/payment/index",
				Sort:       34,
				Visible:    "0",
				IsFrame:    "1",
			},
			{
				MenuId:     805,
				MenuName:   "ProjectAttachment",
				Title:      "资料附件",
				Icon:       "IconSelectAll",
				Path:       "/project-attachments",
				Paths:      "/0/805",
				MenuType:   "C",
				Permission: "",
				ParentId:   0,
				NoCache:    false,
				Breadcrumb: "",
				Component:  "/project/attachment/index",
				Sort:       36,
				Visible:    "0",
				IsFrame:    "1",
			},
		}

		for i := range menus {
			var count int64
			if err := tx.Model(&models.SysMenu{}).Where("path = ?", menus[i].Path).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			if err := tx.Create(&menus[i]).Error; err != nil {
				return err
			}
			menus[i].Paths = fmt.Sprintf("/0/%d", menus[i].MenuId)
			if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", menus[i].MenuId).Update("paths", menus[i].Paths).Error; err != nil {
				return err
			}
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
