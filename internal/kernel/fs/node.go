package fs

// NodeType 定义节点类型
type NodeType string

// Metadata 统一元数据接口，兼容文件和进程元数据
type Metadata interface {
	Format() string
}

// BaseNode 基础节点结构体，包含公共属性
type BaseNode struct {
	Metadata Metadata `json:"metadata"` // 元数据
	Children []*Node  `json:"children"` // 子节点列表
}

// Node 树形节点（组合BaseNode）
type Node struct {
	BaseNode
}

// NewNode 创建容器节点（文件夹/父进程）
func NewNode(metadata Metadata) *Node {
	return &Node{
		BaseNode: BaseNode{
			Metadata: metadata,
			Children: make([]*Node, 0),
		},
	}
}

// AddChild 为容器节点添加子节点
func (n *Node) AddChild(child *Node) error {
	n.Children = append(n.Children, child)
	return nil
}
