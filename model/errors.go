package model

import "errors"

var (
	ErrNotFound       = errors.New("节点不存在")
	ErrAlreadyExists  = errors.New("节点已存在")
	ErrInvalidType    = errors.New("节点类型无效")
	ErrCycle          = errors.New("谱系存在环")
	ErrTagDrift       = errors.New("发布标签已绑定其他节点，不可漂移")
	ErrPublished      = errors.New("节点已发布，不可撤销")
	ErrOrphan         = errors.New("操作将留下孤立节点")
	ErrInputNotFrozen = errors.New("转换输入必须是快照")
)
