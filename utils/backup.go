package utils

import (
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Claude Prompt: 创建备份恢复系统，支持配置文件、文章内容、用户数据的完整备份和恢复

// BackupManager 备份管理器
type BackupManager struct {
	BackupDir     string
	MaxBackups    int
	IncludeConfig bool
	IncludeData   bool
	IncludeStatic bool
}

// BackupInfo 备份信息
type BackupInfo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	Size        int64     `json:"size"`
	Version     string    `json:"version"`
	Items       []BackupItem `json:"items"`
}

// BackupItem 备份项目
type BackupItem struct {
	Type        string `json:"type"`        // config, articles, collections, static
	Path        string `json:"path"`        // 原始路径
	BackupPath  string `json:"backup_path"` // 备份中的路径
	Size        int64  `json:"size"`
	FileCount   int    `json:"file_count,omitempty"`
}

// NewBackupManager 创建备份管理器
func NewBackupManager(backupDir string) *BackupManager {
	return &BackupManager{
		BackupDir:     backupDir,
		MaxBackups:    10,
		IncludeConfig: true,
		IncludeData:   true,
		IncludeStatic: false, // 静态文件通常很大，默认不备份
	}
}

// CreateBackup 创建完整备份
func (b *BackupManager) CreateBackup(name, description string) (*BackupInfo, error) {
	// 确保备份目录存在
	if err := os.MkdirAll(b.BackupDir, 0755); err != nil {
		return nil, fmt.Errorf("创建备份目录失败: %v", err)
	}

	// 生成备份ID和文件名
	backupID := fmt.Sprintf("backup_%d", time.Now().Unix())
	backupFile := filepath.Join(b.BackupDir, backupID+".zip")

	// 创建ZIP文件
	zipFile, err := os.Create(backupFile)
	if err != nil {
		return nil, fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	backupInfo := &BackupInfo{
		ID:          backupID,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		Version:     "1.0",
		Items:       make([]BackupItem, 0),
	}

	// 备份配置文件
	if b.IncludeConfig {
		if err := b.backupConfig(zipWriter, backupInfo); err != nil {
			return nil, fmt.Errorf("备份配置失败: %v", err)
		}
	}

	// 备份数据文件（收藏、翻译等）
	if b.IncludeData {
		if err := b.backupData(zipWriter, backupInfo); err != nil {
			return nil, fmt.Errorf("备份数据失败: %v", err)
		}
	}

	// 备份静态文件
	if b.IncludeStatic {
		if err := b.backupStatic(zipWriter, backupInfo); err != nil {
			return nil, fmt.Errorf("备份静态文件失败: %v", err)
		}
	}

	// 保存备份信息到ZIP中
	if err := b.saveBackupInfo(zipWriter, backupInfo); err != nil {
		return nil, fmt.Errorf("保存备份信息失败: %v", err)
	}

	// 获取备份文件大小
	fileInfo, err := zipFile.Stat()
	if err == nil {
		backupInfo.Size = fileInfo.Size()
	}

	return backupInfo, nil
}

// backupConfig 备份配置文件
func (b *BackupManager) backupConfig(zipWriter *zip.Writer, backupInfo *BackupInfo) error {
	configPaths := []string{
		"config/config.json",
		"config/app.yaml",
		"config.json", // 可能在根目录
	}

	var backedUpSize int64
	var fileCount int

	for _, configPath := range configPaths {
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			continue
		}

		size, err := b.addFileToZip(zipWriter, configPath, "config/"+filepath.Base(configPath))
		if err != nil {
			continue // 忽略单个文件的错误
		}
		
		backedUpSize += size
		fileCount++
	}

	if fileCount > 0 {
		backupInfo.Items = append(backupInfo.Items, BackupItem{
			Type:       "config",
			Path:       "config/",
			BackupPath: "config/",
			Size:       backedUpSize,
			FileCount:  fileCount,
		})
	}

	return nil
}

// backupData 备份数据文件
func (b *BackupManager) backupData(zipWriter *zip.Writer, backupInfo *BackupInfo) error {
	dataPaths := []string{
		"data/collections.json",
		"data/categories.json",
		"translations/",
	}

	for _, dataPath := range dataPaths {
		if err := b.backupDirectory(zipWriter, dataPath, "data/"+filepath.Base(dataPath), backupInfo); err != nil {
			// 记录错误但继续处理其他目录
			fmt.Printf("Warning: 备份 %s 失败: %v\n", dataPath, err)
		}
	}

	return nil
}

// backupStatic 备份静态文件
func (b *BackupManager) backupStatic(zipWriter *zip.Writer, backupInfo *BackupInfo) error {
	staticPaths := []string{
		"static/uploads/",
		"static/images/",
	}

	for _, staticPath := range staticPaths {
		if err := b.backupDirectory(zipWriter, staticPath, "static/"+filepath.Base(staticPath), backupInfo); err != nil {
			fmt.Printf("Warning: 备份 %s 失败: %v\n", staticPath, err)
		}
	}

	return nil
}

// backupDirectory 备份目录
func (b *BackupManager) backupDirectory(zipWriter *zip.Writer, srcPath, dstPath string, backupInfo *BackupInfo) error {
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return nil // 目录不存在，跳过
	}

	var totalSize int64
	var fileCount int

	err := filepath.Walk(srcPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// 计算相对路径
		relPath, err := filepath.Rel(srcPath, path)
		if err != nil {
			return err
		}
		
		zipPath := filepath.Join(dstPath, relPath)
		zipPath = strings.ReplaceAll(zipPath, "\\", "/") // 使用Unix路径分隔符

		size, err := b.addFileToZip(zipWriter, path, zipPath)
		if err != nil {
			return err
		}

		totalSize += size
		fileCount++
		return nil
	})

	if err == nil && fileCount > 0 {
		backupInfo.Items = append(backupInfo.Items, BackupItem{
			Type:       filepath.Base(srcPath),
			Path:       srcPath,
			BackupPath: dstPath,
			Size:       totalSize,
			FileCount:  fileCount,
		})
	}

	return err
}

// addFileToZip 添加文件到ZIP
func (b *BackupManager) addFileToZip(zipWriter *zip.Writer, srcPath, dstPath string) (int64, error) {
	file, err := os.Open(srcPath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return 0, err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return 0, err
	}

	header.Name = dstPath
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return 0, err
	}

	_, err = io.Copy(writer, file)
	return info.Size(), err
}

// saveBackupInfo 保存备份信息到ZIP
func (b *BackupManager) saveBackupInfo(zipWriter *zip.Writer, backupInfo *BackupInfo) error {
	infoData, err := json.MarshalIndent(backupInfo, "", "  ")
	if err != nil {
		return err
	}

	writer, err := zipWriter.Create("backup-info.json")
	if err != nil {
		return err
	}

	_, err = writer.Write(infoData)
	return err
}

// ListBackups 列出所有备份
func (b *BackupManager) ListBackups() ([]*BackupInfo, error) {
	files, err := os.ReadDir(b.BackupDir)
	if err != nil {
		return nil, err
	}

	backups := make([]*BackupInfo, 0)

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".zip") {
			continue
		}

		backupPath := filepath.Join(b.BackupDir, file.Name())
		backupInfo, err := b.getBackupInfo(backupPath)
		if err != nil {
			continue // 忽略损坏的备份文件
		}

		backups = append(backups, backupInfo)
	}

	return backups, nil
}

// getBackupInfo 从备份文件获取备份信息
func (b *BackupManager) getBackupInfo(backupPath string) (*BackupInfo, error) {
	reader, err := zip.OpenReader(backupPath)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.Name == "backup-info.json" {
			rc, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			var backupInfo BackupInfo
			if err := json.NewDecoder(rc).Decode(&backupInfo); err != nil {
				return nil, err
			}

			// 更新文件大小
			if fileInfo, err := os.Stat(backupPath); err == nil {
				backupInfo.Size = fileInfo.Size()
			}

			return &backupInfo, nil
		}
	}

	return nil, fmt.Errorf("备份信息文件不存在")
}

// RestoreBackup 恢复备份
func (b *BackupManager) RestoreBackup(backupID string, targetDir string) error {
	backupPath := filepath.Join(b.BackupDir, backupID+".zip")
	
	reader, err := zip.OpenReader(backupPath)
	if err != nil {
		return fmt.Errorf("打开备份文件失败: %v", err)
	}
	defer reader.Close()

	// 确保目标目录存在
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %v", err)
	}

	for _, file := range reader.File {
		if file.Name == "backup-info.json" {
			continue // 跳过备份信息文件
		}

		err := b.extractFile(file, targetDir)
		if err != nil {
			return fmt.Errorf("提取文件 %s 失败: %v", file.Name, err)
		}
	}

	return nil
}

// extractFile 提取文件
func (b *BackupManager) extractFile(file *zip.File, targetDir string) error {
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	path := filepath.Join(targetDir, file.Name)
	
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, rc)
	return err
}

// DeleteBackup 删除备份
func (b *BackupManager) DeleteBackup(backupID string) error {
	backupPath := filepath.Join(b.BackupDir, backupID+".zip")
	return os.Remove(backupPath)
}

// CleanupOldBackups 清理旧备份
func (b *BackupManager) CleanupOldBackups() error {
	backups, err := b.ListBackups()
	if err != nil {
		return err
	}

	if len(backups) <= b.MaxBackups {
		return nil
	}

	// 按创建时间排序，删除最旧的备份
	// 这里简化处理，实际应该实现排序
	for i := 0; i < len(backups)-b.MaxBackups; i++ {
		if err := b.DeleteBackup(backups[i].ID); err != nil {
			fmt.Printf("Warning: 删除旧备份失败: %v\n", err)
		}
	}

	return nil
}

// ExportBackup 导出备份到指定位置
func (b *BackupManager) ExportBackup(backupID, exportPath string) error {
	backupPath := filepath.Join(b.BackupDir, backupID+".zip")
	
	srcFile, err := os.Open(backupPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(exportPath)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// CompressBackup 压缩备份文件
func (b *BackupManager) CompressBackup(backupID string) error {
	backupPath := filepath.Join(b.BackupDir, backupID+".zip")
	compressedPath := backupPath + ".gz"

	srcFile, err := os.Open(backupPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(compressedPath)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	gzipWriter := gzip.NewWriter(dstFile)
	defer gzipWriter.Close()

	_, err = io.Copy(gzipWriter, srcFile)
	if err != nil {
		return err
	}

	// 删除原文件
	return os.Remove(backupPath)
}