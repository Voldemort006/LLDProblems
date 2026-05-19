package domain

type File struct {
	*BaseEntity
	Content string
}

func NewFile(name, content string) *File {
	return &File{
		BaseEntity: NewBaseEntity(name),
		Content:    content,
	}
}

func (f *File) GetContent() string {
	return f.Content
}

func (f *File) SetContent(content string) {
	f.Content = content
}

func (f *File) IsDirectory() bool {
	return false
}
