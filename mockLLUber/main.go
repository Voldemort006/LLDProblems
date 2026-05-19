package main

import (
	"strings"
	"unicode"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

// implement inheritance

type File struct {
	Id      string
	Name    string
	Content string
	Parent  IFileEntity
}

type Directory struct {
	Id       string
	Name     string
	Children []IFileEntity
	Parent   IFileEntity
}

type IFileEntity interface {
	GetType() string
	//GetChildren() []IFileEntity
	GetParent(id string) IFileEntity
	GetName(id string) string
}

type FileService struct {
	Files map[string]*File
}

type DirectoryService struct {
	Directories map[string]*Directory
}

func NewFileService() *FileService {
	return &FileService{
		Files: make(map[string]*File),
	}
}

func NewDirectoryService() *DirectoryService {
	return &DirectoryService{
		Directories: make(map[string]*Directory),
	}
}

func (fs *FileService) AddFile(id string, name string, content string, parent IFileEntity) *File {
	fs.Files[id] = &File{
		Id:      id,
		Name:    name,
		Content: content,
		Parent:  parent,
	}

	return fs.Files[id]
}

func (fs *FileService) GetType() string {
	return "FILE" // make this as constant
}

func (fs *FileService) GetName(id string) string {
	if _, ok := fs.Files[id]; !ok {
		return ""
	}

	return fs.Files[id].Name
}

func (fs *FileService) GetParent(id string) IFileEntity {
	if _, ok := fs.Files[id]; !ok {
		return nil
	}

	return fs.Files[id].Parent
}

func (fs *DirectoryService) GetType() string {
	return "DIRECTORY"
}

func (fs *DirectoryService) GetParent(id string) IFileEntity {
	if _, ok := fs.Directories[id]; !ok {
		return nil
	}

	return fs.Directories[id].Parent
}

func (fs *DirectoryService) GetChildren(id string) []IFileEntity {
	if _, ok := fs.Directories[id]; !ok {
		return []IFileEntity{}
	}

	return fs.Directories[id].Children
}

func (fs *DirectoryService) AddDirectory(id string, name string, parent IFileEntity) *Directory {
	fs.Directories[id] = &Directory{
		Id:       id,
		Name:     name,
		Children: make([]IFileEntity, 0),
		Parent:   parent,
	}

	return fs.Directories[id]
}

func (fs *DirectoryService) GetDirectory(name string) *Directory {
	for _, dir := range fs.Directories {
		if dir.Name == name {
			return dir
		}
	}

	return nil
}

func (fs *DirectoryService) GetName(id string) string {
	if _, ok := fs.Directories[id]; !ok {
		return ""
	}

	return fs.Directories[id].Name
}

func (fs *DirectoryService) HasChildren(id string, childId string, name string) bool {
	for _, child := range fs.Directories[id].Children {
		if child.GetName(childId) == name {
			return true
		}
	}

	return false
}

func (fs *DirectoryService) GetDirectory(id string) *Directory {

}

type FileSystem struct {
	Root             *Directory
	CurrPath         []IFileEntity
	FileService      *FileService
	DirectoryService *DirectoryService
}

func NewFileSystem(fileService *FileService, directoryService *DirectoryService) *FileSystem {
	root := directoryService.AddDirectory("root", "root", nil)
	currPath := []IFileEntity{root.Parent}

	return &FileSystem{
		Root:             root,
		CurrPath:         currPath,
		FileService:      fileService,
		DirectoryService: directoryService,
	}
}

func (fs *FileSystem) MakeDirectory(path string, id, name string) *Directory {
	parent := fs.GetParentPath(path)

	if parent == nil {
		return nil
	}

	d :=  &Directory{
		Id: id,
		Name: name,
		Children: make([]IFileEntity, 0),
		Parent: fs.DirectoryService.GetFile(parent.Id),
	}

	parent.Children = append(parent.Children, d)

	return d
}

func (fs *FileSystem) GetParentPath(path string) *Directory {
	if path == "" || path[0] != '/' {
		return nil
	}

	if path[0] == '/' {
		return fs.Root
	}

	// we need to split by '/' -> discard the first element
	parts := strings.Split(path, "/")

	p := fs.Root

	for i := 1; i < len(parts); i++ {
		if fs.DirectoryService.GetDirectory(parts[i]) == nil {
			return nil
		}

		if !fs.DirectoryService.HasChildren(p.Id, p.Id, p.Name) {
			return nil
		}

		p = fs.DirectoryService.GetDirectory(parts[i])
	}

	return p
}

func main() {

}
