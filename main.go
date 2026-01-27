package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:stubs
var stubs embed.FS

func main() {
	// 获取命令行参数，默认使用当前目录
	var targetDir string
	if len(os.Args) >= 2 {
		targetDir = os.Args[1]
	} else {
		var err error
		targetDir, err = os.Getwd()
		if err != nil {
			fmt.Printf("Error getting current directory: %v\n", err)
			os.Exit(1)
		}
	}

	// 检查目标目录是否存在且非空
	if err := checkTargetDir(targetDir); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// 创建目标目录
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		fmt.Printf("Error creating directory %s: %v\n", targetDir, err)
		os.Exit(1)
	}

	// 遍历 stubs 目录中的所有文件
	err := fs.WalkDir(stubs, "stubs", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录本身
		if d.IsDir() {
			return nil
		}

		// 读取文件内容
		content, err := stubs.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}

		// 获取相对于 stubs 目录的路径
		relPath, err := filepath.Rel("stubs", path)
		if err != nil {
			return fmt.Errorf("getting relative path: %w", err)
		}

		// 去除 .txt 扩展名
		outputPath := strings.TrimSuffix(relPath, ".txt")

		// 构建目标文件的完整路径
		targetPath := filepath.Join(targetDir, outputPath)

		// 创建必要的子目录
		targetFileDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(targetFileDir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", targetFileDir, err)
		}

		// 写入文件
		if err := os.WriteFile(targetPath, content, 0644); err != nil {
			return fmt.Errorf("writing %s: %w", targetPath, err)
		}

		fmt.Printf("Created: %s\n", targetPath)
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSuccessfully initialized workspace in %s\n", targetDir)
}

// checkTargetDir 检查目标目录是否不存在或为空目录
func checkTargetDir(dir string) error {
	// 检查目录是否存在
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		// 目录不存在，可以创建
		return nil
	}
	if err != nil {
		return fmt.Errorf("checking directory %s: %w", dir, err)
	}

	// 目录存在，检查是否为目录
	if !info.IsDir() {
		return fmt.Errorf("%s exists but is not a directory", dir)
	}

	// 检查目录是否为空
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading directory %s: %w", dir, err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("directory %s is not empty", dir)
	}

	return nil
}
