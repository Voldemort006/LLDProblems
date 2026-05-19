package domain

type Folder struct {
	*BaseEntity
	Children map[string]IStorageEntity
}

func NewFolder(name string) *Folder {
	return &Folder{
		BaseEntity: NewBaseEntity(name),
		Children:   make(map[string]IStorageEntity),
	}
}

func (f *Folder) IsDirectory() bool {
	return true
}

func (f *Folder) GetChildren() []IStorageEntity {
	allChildren := make([]IStorageEntity, 0)

	for _, child := range f.Children {
		allChildren = append(allChildren, child)
	}

	return allChildren
}

func (f *Folder) HasChild(name string) bool {
	_, exists := f.Children[name]

	return exists
}

func (f *Folder) GetChild(name string) IStorageEntity {
	child, exists := f.Children[name]

	if !exists {
		return nil
	}

	return child
}

func (f *Folder) AddChild(child IStorageEntity) {
	f.Children[child.GetName()] = child
}

func (f *Folder) RemoveChild(name string) {
	delete(f.Children, name)
}

func (f *Folder) UpdateChild(oldName, newName string) IStorageEntity {
	child := f.GetChild(oldName)

	if child == nil {
		return nil
	}

	delete(f.Children, oldName)
	child.SetName(newName)

	f.AddChild(child)

	return child
}
