package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// DefaultChunkMaxAge 未完成分片会话保留时长，超时后启动时自动清理。
const DefaultChunkMaxAge = 72 * time.Hour

const ChunkTempDir = "data/files/.chunks"

// ChunkSizeBytes 与前端分片大小保持一致（5MB）。
const ChunkSizeBytes = 5 * 1024 * 1024

var chunkNamespace = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

// ChunkSessionMeta 分片上传会话元数据，用于断点续传校验。
type ChunkSessionMeta struct {
	Fingerprint string `json:"fingerprint"`
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
	TotalChunks int    `json:"totalChunks"`
	ProjectId   int    `json:"projectId"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// UploadIDFromFingerprint 由文件指纹生成稳定的 uploadId（同文件同项目可续传）。
func UploadIDFromFingerprint(fingerprint string) string {
	return uuid.NewSHA1(chunkNamespace, []byte(fingerprint)).String()
}

// IsValidUploadID 校验分片上传会话 ID 格式，防止路径穿越。
func IsValidUploadID(uploadID string) bool {
	_, err := uuid.Parse(uploadID)
	return err == nil
}

func chunkMetaPath(uploadID string) string {
	return filepath.Join(ChunkSessionDir(uploadID), "meta.json")
}

// SaveChunkSessionMeta 保存或更新分片会话元数据。
func SaveChunkSessionMeta(uploadID string, meta ChunkSessionMeta) error {
	if !IsValidUploadID(uploadID) {
		return fmt.Errorf("uploadId 非法")
	}
	if err := os.MkdirAll(ChunkSessionDir(uploadID), 0755); err != nil {
		return err
	}
	meta.UpdatedAt = time.Now().Unix()
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(chunkMetaPath(uploadID), data, 0644)
}

// LoadChunkSessionMeta 读取分片会话元数据。
func LoadChunkSessionMeta(uploadID string) (*ChunkSessionMeta, bool) {
	if !IsValidUploadID(uploadID) {
		return nil, false
	}
	data, err := os.ReadFile(chunkMetaPath(uploadID))
	if err != nil {
		return nil, false
	}
	var meta ChunkSessionMeta
	if err = json.Unmarshal(data, &meta); err != nil {
		return nil, false
	}
	return &meta, true
}

// ChunkPartExpectedSize 计算某个分片的预期字节数。
func ChunkPartExpectedSize(chunkIndex, totalChunks int, fileSize int64) int64 {
	if totalChunks <= 0 || chunkIndex < 0 || chunkIndex >= totalChunks {
		return 0
	}
	if chunkIndex < totalChunks-1 {
		return ChunkSizeBytes
	}
	if fileSize <= 0 {
		return ChunkSizeBytes
	}
	remainder := fileSize % ChunkSizeBytes
	if remainder == 0 {
		return ChunkSizeBytes
	}
	return remainder
}

// ListValidUploadedChunks 返回已完整上传的分片序号（大小校验通过）。
func ListValidUploadedChunks(uploadID string, totalChunks int, fileSize int64) ([]int, error) {
	if !IsValidUploadID(uploadID) {
		return nil, fmt.Errorf("uploadId 非法")
	}
	uploaded := make([]int, 0, totalChunks)
	for i := 0; i < totalChunks; i++ {
		partPath := ChunkPartPath(uploadID, i)
		info, err := os.Stat(partPath)
		if err != nil {
			continue
		}
		expected := ChunkPartExpectedSize(i, totalChunks, fileSize)
		if info.Size() == expected {
			uploaded = append(uploaded, i)
			continue
		}
		_ = os.Remove(partPath)
	}
	return uploaded, nil
}

// ChunkSessionDir 返回某次分片上传的临时目录。
func ChunkSessionDir(uploadID string) string {
	return filepath.Join(ChunkTempDir, uploadID)
}

// ChunkPartPath 返回单个分片文件路径。
func ChunkPartPath(uploadID string, chunkIndex int) string {
	return filepath.Join(ChunkSessionDir(uploadID), fmt.Sprintf("%d.part", chunkIndex))
}

// SaveChunkPart 流式写入分片内容。
func SaveChunkPart(uploadID string, chunkIndex int, src io.Reader) error {
	if !IsValidUploadID(uploadID) {
		return fmt.Errorf("uploadId 非法")
	}
	dir := ChunkSessionDir(uploadID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	partPath := ChunkPartPath(uploadID, chunkIndex)
	dst, err := os.OpenFile(partPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

// MergeChunkParts 按序合并分片到目标文件，并清理临时目录。
func MergeChunkParts(uploadID string, totalChunks int, destPath string, expectedSize int64) error {
	if !IsValidUploadID(uploadID) {
		return fmt.Errorf("uploadId 非法")
	}
	if totalChunks <= 0 {
		return fmt.Errorf("分片数量非法")
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	dst, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	defer dst.Close()

	var mergedSize int64
	for i := 0; i < totalChunks; i++ {
		partPath := ChunkPartPath(uploadID, i)
		if _, statErr := os.Stat(partPath); statErr != nil {
			return fmt.Errorf("分片 %s 缺失", strconv.Itoa(i))
		}
		src, openErr := os.Open(partPath)
		if openErr != nil {
			return openErr
		}
		n, copyErr := io.Copy(dst, src)
		_ = src.Close()
		if copyErr != nil {
			return copyErr
		}
		mergedSize += n
	}

	if expectedSize > 0 && mergedSize != expectedSize {
		_ = os.Remove(destPath)
		return fmt.Errorf("合并后文件大小与预期不符")
	}

	_ = RemoveChunkSession(uploadID)
	return nil
}

// RemoveChunkSession 删除分片临时目录。
func RemoveChunkSession(uploadID string) error {
	if !IsValidUploadID(uploadID) {
		return nil
	}
	return os.RemoveAll(ChunkSessionDir(uploadID))
}

// chunkSessionModTime 取会话最后活动时间（优先 meta.json）。
func chunkSessionModTime(uploadID string) (time.Time, bool) {
	metaPath := chunkMetaPath(uploadID)
	if info, err := os.Stat(metaPath); err == nil {
		return info.ModTime(), true
	}
	dir := ChunkSessionDir(uploadID)
	if info, err := os.Stat(dir); err == nil {
		return info.ModTime(), true
	}
	return time.Time{}, false
}

// CleanupExpiredChunkSessions 清理超过 maxAge 未合并的分片临时目录。
func CleanupExpiredChunkSessions(maxAge time.Duration) (int, error) {
	if maxAge <= 0 {
		maxAge = DefaultChunkMaxAge
	}
	entries, err := os.ReadDir(ChunkTempDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	cutoff := time.Now().Add(-maxAge)
	removed := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		uploadID := entry.Name()
		if !IsValidUploadID(uploadID) {
			continue
		}
		modTime, ok := chunkSessionModTime(uploadID)
		if !ok || modTime.After(cutoff) {
			continue
		}
		if err := RemoveChunkSession(uploadID); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
