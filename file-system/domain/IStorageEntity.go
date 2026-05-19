package domain

type IStorageEntity interface {
	GetName() string
	GetParent() *Folder
	SetName(name string)
	SetParent(parent *Folder)
	IsDirectory() bool
	GetPath() string
}

type BaseEntity struct {
	Name   string
	Parent *Folder
}

func NewBaseEntity(name string) *BaseEntity {
	return &BaseEntity{
		Name:   name,
		Parent: nil,
	}
}

func (b *BaseEntity) GetName() string {
	return b.Name
}

func (b *BaseEntity) GetParent() *Folder {
	return b.Parent
}

func (b *BaseEntity) SetName(name string) {
	b.Name = name
}

func (b *BaseEntity) SetParent(parent *Folder) {
	b.Parent = parent
}

func (b *BaseEntity) GetPath() string {
	if b.Parent == nil {
		return b.Name
	}

	parentPath := b.Parent.GetPath()

	if parentPath == "/" {
		return parentPath + b.Name
	}

	return parentPath + "/" + b.Name
}
