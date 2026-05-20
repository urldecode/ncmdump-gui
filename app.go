package main

import (
	"context"
	"path/filepath"
	"strings"
	"ncmdump-gui/backend/ncm"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
)

// App struct
type App struct {
	ctx       context.Context
	decryptor *ncm.Decryptor
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		decryptor: ncm.NewDecryptor(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SelectFiles 选择 NCM 文件
func (a *App) SelectFiles() []string {
	files, _ := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 NCM 文件",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "NCM 文件",
				Pattern:     "*.ncm",
			},
		},
	})
	
	// OpenFileDialog 返回的是单个文件路径字符串
	if files == "" {
		return []string{}
	}
	
	return []string{files}
}

// SelectDirectory 选择目录
func (a *App) SelectDirectory() string {
	dir, _ := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择目录",
	})
	
	return dir
}

// ScanDirectory 递归扫描目录，返回所有 .ncm 文件路径
func (a *App) ScanDirectory(dir string) []string {
	var ncmFiles []string
	
	// 使用 filepath.Walk 递归遍历目录
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 跳过错误文件
		}
		
		// 只处理文件，跳过目录
		if info.IsDir() {
			return nil
		}
		
		// 检查是否为 .ncm 文件（不区分大小写）
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".ncm" {
			// 转换为绝对路径
			absPath, err := filepath.Abs(path)
			if err == nil {
				ncmFiles = append(ncmFiles, absPath)
			}
		}
		
		return nil
	})
	
	if err != nil {
		return []string{}
	}
	
	return ncmFiles
}

// DecryptFiles 批量解密 NCM 文件
func (a *App) DecryptFiles(files []string, outputDir string, copyLyrics bool) map[string]interface{} {
	results := make([]map[string]interface{}, 0)
	successCount := 0
	failedCount := 0
	lyricsCount := 0

	for _, filePath := range files {
		result, _ := a.decryptor.DecryptFile(filePath, outputDir, copyLyrics)
		
		resultMap := map[string]interface{}{
			"success":       result.Success,
			"input_file":    result.InputFile,
			"output_file":   result.OutputFile,
			"format":        result.Format,
			"lyrics_file":   result.LyricsFile,
			"metadata":      result.Metadata,
			"error_message": result.ErrorMessage,
		}
		
		results = append(results, resultMap)
		
		if result.Success {
			successCount++
			if result.LyricsFile != "" {
				lyricsCount++
			}
		} else {
			failedCount++
		}
	}

	return map[string]interface{}{
		"results":       results,
		"success_count": successCount,
		"failed_count":  failedCount,
		"lyrics_count":  lyricsCount,
	}
}
