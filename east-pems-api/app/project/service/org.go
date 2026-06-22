package service

import (
	"strings"
)

const projectOrgDictType = "project_org"

// SearchOrgNames 按关键字搜索单位名称，无关键字时按使用频次排序。
func (e *Project) SearchOrgNames(keyword string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	trimmed := strings.TrimSpace(keyword)
	likeKeyword := "%" + trimmed + "%"
	matchAll := trimmed == ""

	sql := `
SELECT name FROM (
	SELECT party_a AS name FROM project WHERE party_a != ''
	UNION ALL
	SELECT party_b AS name FROM project WHERE party_b != ''
	UNION ALL
	SELECT supervisor AS name FROM project WHERE supervisor != ''
	UNION ALL
	SELECT designer AS name FROM project WHERE designer != ''
	UNION ALL
	SELECT party_a AS name FROM contract WHERE party_a != ''
	UNION ALL
	SELECT party_b AS name FROM contract WHERE party_b != ''
	UNION ALL
	SELECT dict_label AS name FROM sys_dict_data WHERE dict_type = ? AND status = '2' AND dict_label != ''
) AS org_names
WHERE (? = 1 OR name LIKE ?)
GROUP BY name
ORDER BY COUNT(*) DESC, name ASC
LIMIT ?`

	names := make([]string, 0)
	err := e.Orm.Raw(
		sql,
		projectOrgDictType,
		matchAll,
		likeKeyword,
		limit,
	).Scan(&names).Error
	if err != nil {
		return nil, err
	}
	return names, nil
}
