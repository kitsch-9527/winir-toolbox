package zip

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/yeka/zip"

	"github.com/kitsch-9527/winir-toolbox/internal/common"
)

type Compress struct {
	SrcDir   string
	DestZip  string
	Password string // AES-256 加密密码
}

// CompressFolder 将指定文件夹压缩为ZIP文件，并自动验证
func CompressFolder(c Compress) error {
	common.LogF("压缩文件 %s -> %s ", c.SrcDir, c.DestZip)
	// 检查源文件夹是否存在
	if _, err := os.Stat(c.SrcDir); os.IsNotExist(err) {
		return common.NewErrorf("源文件夹不存在: %s", c.SrcDir)
	}
	// 创建目标ZIP文件
	destFile, err := os.Create(c.DestZip)
	if err != nil {
		return common.NewErrorf("无法创建ZIP文件: %v", err)
	}
	defer destFile.Close()
	// 创建ZIP写入器
	zipWriter := zip.NewWriter(destFile)
	defer zipWriter.Close()
	// 遍历源文件夹并添加文件到ZIP
	err = filepath.Walk(c.SrcDir, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// 创建ZIP文件中的相对路径
		relativePath, err := filepath.Rel(c.SrcDir, filePath)
		if err != nil {
			return err
		}
		// 如果是目录，创建目录条目
		if info.IsDir() {
			_, err := zipWriter.Create(relativePath + "/")
			return err
		}
		// 打开源文件
		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()
		// 在ZIP中创建文件条目（支持密码加密）
		var zipFile io.Writer
		if c.Password != "" {
			zipFile, err = zipWriter.Encrypt(relativePath, c.Password, zip.AES256Encryption)
		} else {
			zipFile, err = zipWriter.Create(relativePath)
		}
		if err != nil {
			return err
		}
		// 将文件内容写入ZIP
		_, err = io.Copy(zipFile, file)
		return err
	})

	if err != nil {
		return common.NewErrorf("压缩过程出错: %v", err)
	}

	// 确保ZIP写入器正确关闭
	if err := zipWriter.Close(); err != nil {
		return common.NewErrorf("关闭ZIP写入器失败: %v", err)
	}

	if _, err := os.Stat(c.DestZip); os.IsNotExist(err) {
		return errors.New("ZIP文件创建失败")
	}

	return nil
}
