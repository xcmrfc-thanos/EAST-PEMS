package service

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func buildAutoCode(prefix string, now time.Time, suffix int) string {
	base := fmt.Sprintf("%s_%s", prefix, now.Format("20060102150405"))
	if suffix > 0 {
		return fmt.Sprintf("%s_%02d", base, suffix)
	}
	return base
}

func ensureAutoCode(tx *gorm.DB, model interface{}, column string, prefix string, now time.Time) (string, error) {
	base := buildAutoCode(prefix, now, 0)
	var count int64
	if err := tx.Model(model).Where(fmt.Sprintf("%s LIKE ?", column), base+"%").Count(&count).Error; err != nil {
		return "", err
	}
	if count == 0 {
		return base, nil
	}
	for suffix := 1; suffix < 100; suffix++ {
		candidate := buildAutoCode(prefix, now, suffix)
		var exists int64
		if err := tx.Model(model).Where(fmt.Sprintf("%s = ?", column), candidate).Count(&exists).Error; err != nil {
			return "", err
		}
		if exists == 0 {
			return candidate, nil
		}
	}
	return "", errors.New("编号生成失败")
}
