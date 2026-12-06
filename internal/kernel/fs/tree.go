package fs

import (
	"os"
	"path/filepath"
	"time"

	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	"github.com/kitsch-9527/winir-toolbox/internal/common"
)

func Tree(path string, t TreeType) Node {
	root := NewNode(FolderMetadata{Path: path})
	FileTree(root, t, path, 1)
	return *root
}

func FileTree(node *Node, t TreeType, p string, depth int) {
	dirs, err := os.ReadDir(p)
	if err != nil {
		common.ErrLog(err)
		return
	}
	var dirsEntry []os.DirEntry
	if t.All {
		dirsEntry = dirs
	} else {
		for _, dir := range dirs {
			if !shouldSkip(dir.Name()) && !isHiddenFile(filepath.Join(p, dir.Name())) {
				dirsEntry = append(dirsEntry, dir)
			}
		}
	}
	for _, dirEntry := range dirsEntry {
		switch dirEntry.IsDir() {
		case true:
			floder := FolderMetadata{
				Kingd: Folder,
				Path:  dirEntry.Name(),
			}
			floderNode := NewNode(floder)
			node.AddChild(floderNode)
			if t.Depth <= 0 || depth < t.Depth {
				FileTree(floderNode, t, filepath.Join(p, dirEntry.Name()), depth+1)
			}
		case false:
			if t.Dir {
				continue
			}
			fileInfo, err := dirEntry.Info()
			if err != nil {
				common.ErrLog(err)
				continue
			}
			size := common.FormatBytesSize(fileInfo.Size())
			file := FileMetadata{
				Kingd:   File,
				Size:    size,
				ModTime: formatTime(fileInfo.ModTime()),
				Path:    fileInfo.Name(),
			}
			node.AddChild(NewNode(file))
		}
	}
}

func shouldSkip(name string) bool {
	return len(name) > 0 && name[0] == '.'
}

func isHiddenFile(path string) bool {
	attrs, err := wcorefxfs.Attrs(path)
	if err != nil {
		return false
	}
	return attrs&0x2 != 0 // FILE_ATTRIBUTE_HIDDEN = 0x2
}

func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}
