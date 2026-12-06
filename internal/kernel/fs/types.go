package fs

import "fmt"

// TreeType 控制树遍历的过滤选项。
type TreeType struct {
	All   bool
	Dir   bool
	File  bool
	Depth int // 最大递归深度，0 表示不限制
}

const (
	Folder NodeType = "folder"
	File   NodeType = "file"
)

// FolderMetadata 目录节点元数据。
type FolderMetadata struct {
	Kingd NodeType `json:"type,omitempty"`
	Path  string   `json:"path,omitempty"`
}

func (f FolderMetadata) Format() string {
	return fmt.Sprintf("%s ", f.Path)
}

// FileMetadata 文件节点元数据。
type FileMetadata struct {
	Kingd   NodeType `json:"type,omitempty"`
	Path    string   `json:"path,omitempty"`
	Size    string   `json:"file_size,omitempty"`
	ModTime string   `json:"time,omitempty"`
}

func (f FileMetadata) Format() string {
	return fmt.Sprintf("%s (%s) %s", f.Path, f.Size, f.ModTime)
}
