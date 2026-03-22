package upload

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Allowed MIME types and their magic number signatures
var allowedTypes = map[string][]byte{
	"image/jpeg":         {0xFF, 0xD8, 0xFF},
	"image/png":          {0x89, 0x50, 0x4E, 0x47},
	"image/gif":          {0x47, 0x49, 0x46, 0x38},
	"application/pdf":    {0x25, 0x50, 0x44, 0x46},
	"text/plain":         {},
	"text/csv":           {},
	"application/json":   {},
	"application/xml":    {},
	"text/html":          {},
	"application/msword": {0xD0, 0xCF, 0x11, 0xE0},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": {},
}

// AllowedExtensions 文件扩展名映射
var AllowedExtensions = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".pdf":  "application/pdf",
	".txt":  "text/plain",
	".csv":  "text/csv",
	".json": "application/json",
	".xml":  "application/xml",
	".html": "text/html",
	".htm":  "text/html",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".md":   "text/plain",
	".log":  "text/plain",
}

// MaxFileSize 最大文件大小 (10MB)
const MaxFileSize = 10 * 1024 * 1024

// FileValidator 文件验证器
type FileValidator struct {
	MaxSize int64
}

// NewFileValidator 创建文件验证器
func NewFileValidator(maxSize int64) *FileValidator {
	if maxSize <= 0 {
		maxSize = MaxFileSize
	}
	return &FileValidator{MaxSize: maxSize}
}

// ValidateFile 验证文件
func (v *FileValidator) ValidateFile(filename string, content []byte) error {
	ext := strings.ToLower(filepath.Ext(filename))

	mimeType, ok := AllowedExtensions[ext]
	if !ok {
		return fmt.Errorf("forbidden file extension: %s", ext)
	}

	if len(content) > int(v.MaxSize) {
		return fmt.Errorf("file size exceeds maximum allowed size of %d bytes", v.MaxSize)
	}

	if signatures, ok := allowedTypes[mimeType]; ok && len(signatures) > 0 {
		if !bytes.HasPrefix(content, signatures) {
			return fmt.Errorf("file content does not match declared type: %s", mimeType)
		}
	}

	return nil
}

// ValidateExtension 验证文件扩展名
func ValidateExtension(filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	mimeType, ok := AllowedExtensions[ext]
	if !ok {
		return "", fmt.Errorf("forbidden file extension: %s", ext)
	}
	return mimeType, nil
}

// ValidateContentType 验证Content-Type
func ValidateContentType(contentType string) error {
	for allowed := range allowedTypes {
		if contentType == allowed {
			return nil
		}
	}
	return fmt.Errorf("forbidden content type: %s", contentType)
}

// Storage 存储接口
type Storage interface {
	// Save 保存文件
	Save(file io.Reader, path string) error
	// Delete 删除文件
	Delete(path string) error
	// Exists 检查文件是否存在
	Exists(path string) bool
	// URL 获取文件访问URL
	URL(path string) string
	// Size 获取文件大小
	Size(path string) (int64, error)
}

// LocalStorage 本地存储
type LocalStorage struct {
	BasePath string // 存储根目录
	BaseURL  string // 访问URL前缀
}

// NewLocalStorage 创建本地存储实例
func NewLocalStorage(basePath, baseURL string) *LocalStorage {
	return &LocalStorage{
		BasePath: basePath,
		BaseURL:  baseURL,
	}
}

// Save 保存文件到本地
func (s *LocalStorage) Save(file io.Reader, path string) error {
	fullPath := filepath.Join(s.BasePath, path)

	// 创建目录
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 创建文件
	dst, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// 复制数据
	if _, err := io.Copy(dst, file); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	return nil
}

// Delete 删除本地文件
func (s *LocalStorage) Delete(path string) error {
	fullPath := filepath.Join(s.BasePath, path)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// Exists 检查文件是否存在
func (s *LocalStorage) Exists(path string) bool {
	fullPath := filepath.Join(s.BasePath, path)
	_, err := os.Stat(fullPath)
	return err == nil
}

// URL 获取文件访问URL
func (s *LocalStorage) URL(path string) string {
	return s.BaseURL + "/" + path
}

// Size 获取文件大小
func (s *LocalStorage) Size(path string) (int64, error) {
	fullPath := filepath.Join(s.BasePath, path)
	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// EnsureDir 确保目录存在
func (s *LocalStorage) EnsureDir(subPath string) error {
	fullPath := filepath.Join(s.BasePath, subPath)
	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	// 设置目录权限
	if err := os.Chmod(fullPath, 0755); err != nil {
		return fmt.Errorf("failed to set directory permissions: %w", err)
	}
	return nil
}

// GetFullPath 获取完整路径
func (s *LocalStorage) GetFullPath(path string) string {
	return filepath.Join(s.BasePath, path)
}
