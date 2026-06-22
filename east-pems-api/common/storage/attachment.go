package storage

import (
	"path/filepath"
	"strconv"
	"strings"
)

const AttachmentRootDir = "data/files"

// AttachmentProjectDir 返回项目附件在磁盘上的目录（相对进程工作目录）。
func AttachmentProjectDir(projectID int) string {
	return filepath.Join(AttachmentRootDir, "project", strconv.Itoa(projectID))
}

// AttachmentURLPath 返回写入数据库与对外访问的 URL 路径（以 /files 开头）。
func AttachmentURLPath(projectID int, fileName string) string {
	return filepath.ToSlash(filepath.Join("/files/project", strconv.Itoa(projectID), fileName))
}

// ResolveAttachmentDiskPath 将库中 filePath 解析为磁盘路径，兼容旧版 static/uploadfile 路径。
func ResolveAttachmentDiskPath(filePath string) string {
	filePath = strings.TrimPrefix(strings.TrimSpace(filePath), "/")
	if filePath == "" {
		return ""
	}
	if strings.HasPrefix(filePath, "files/") {
		return filepath.Join(AttachmentRootDir, strings.TrimPrefix(filePath, "files/"))
	}
	return filepath.FromSlash(filePath)
}
