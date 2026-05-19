package service

import (
	"file-system/domain"
	"fmt"
	"strings"
)

type FileSystem struct {
	Root *domain.Folder
}

func NewFileSystem() *FileSystem {
	return &FileSystem{
		Root: domain.NewFolder("/"),
	}
}

func (fs *FileSystem) CreateFolder(path string) (*domain.Folder, error) {
	if path == "/" {
		return nil, fmt.Errorf("root already exits")
	}

	if path[len(path)-1] == '/' {
		return nil, fmt.Errorf("invalid path. given path ends with '/'")
	}

	err, parent := fs.ResolveParent(path)

	if err != nil {
		return nil, err
	}

	folderName := ExtractName(path)

	if parent.HasChild(folderName) {
		return nil, fmt.Errorf("folder already exists")
	}

	folder := domain.NewFolder(folderName)

	parent.AddChild(folder)

	folder.SetParent(parent)

	return folder, nil
}

func (fs *FileSystem) CreateFile(path, content string) (*domain.File, error) {
	if path == "/" {
		return nil, fmt.Errorf("root already exits")
	}

	if path[len(path)-1] == '/' {
		return nil, fmt.Errorf("invalid path. given path ends with '/'")
	}

	err, parent := fs.ResolveParent(path)

	if err != nil {
		return nil, err
	}

	fileName := ExtractName(path)

	if parent.HasChild(fileName) {
		return nil, fmt.Errorf("folder already exists")
	}

	file := domain.NewFile(fileName, content)

	parent.AddChild(file)

	file.SetParent(parent)

	return file, nil
}

func (fs *FileSystem) List(path string) error {
	err, entity := fs.ResolvePath(path)

	if err != nil {
		return err
	}

	if !entity.IsDirectory() {
		return fmt.Errorf("not a directory")
	}

	for i, child := range entity.(*domain.Folder).GetChildren() {
		fmt.Printf("%+v. %+v\n", i, child.GetName())
	}

	return nil
}

func (fs *FileSystem) Rename(path, newName string) (error, domain.IStorageEntity) {
	if path == "/" {
		return fmt.Errorf("root can not be renamed"), nil
	}

	if newName == "" || strings.Contains(newName, "/") {
		return fmt.Errorf("invalid name"), nil
	}

	err, parent := fs.ResolveParent(path)

	if err != nil {
		return err, nil
	}

	if !parent.IsDirectory() {
		return fmt.Errorf("not a directory"), nil
	}

	entityName := ExtractName(path)

	if !parent.HasChild(entityName) {
		return fmt.Errorf("not a child"), nil
	}

	if parent.HasChild(newName) {
		return fmt.Errorf("entity already exists"), nil
	}

	updatedChild := parent.UpdateChild(entityName, newName)

	if updatedChild == nil {
		return fmt.Errorf("error occurred while updating child"), nil
	}

	return nil, updatedChild
}

func (fs *FileSystem) Delete(path string) error {
	if path == "/" {
		return fmt.Errorf("can not delete root. are you idiot trying to delete root")
	}

	if path[len(path)-1] == '/' {
		return fmt.Errorf("invalid path. given path ends with '/'")
	}

	err, parent := fs.ResolveParent(path)

	if err != nil {
		return err
	}

	entityName := ExtractName(path)

	if !parent.HasChild(entityName) {
		return fmt.Errorf("directory doesn't exits")
	}

	parent.RemoveChild(entityName)

	return nil
}

func (fs *FileSystem) Move(srcPath, destPath string) error {
	if srcPath == "/" {
		return fmt.Errorf("can not move root")
	}

	if srcPath == destPath {
		return fmt.Errorf("srcPath and destPath cannot be the same")
	}

	err, srcParent := fs.ResolveParent(srcPath)

	if err != nil {
		return err
	}

	entityName := ExtractName(srcPath)

	if !srcParent.HasChild(entityName) {
		return fmt.Errorf("source doesn't exists")
	}

	err, destParent := fs.ResolveParent(destPath)

	if err != nil {
		return err
	}

	destName := ExtractName(destPath)

	if destParent.HasChild(destName) {
		return fmt.Errorf("destination already exists")
	}

	entity := srcParent.GetChild(entityName)

	if entity.IsDirectory() {
		curr := destParent

		for curr != nil {
			if curr == entity {
				return fmt.Errorf("cannot move folder into itself")
			}

			curr = curr.GetParent()
		}
	}

	srcParent.RemoveChild(entityName)

	entity.SetName(destName)

	destParent.AddChild(entity)

	return nil
}

func (fs *FileSystem) ResolveParent(path string) (error, *domain.Folder) {
	if path == "/" {
		return fmt.Errorf("root has no parent"), nil
	}

	if path == "" {
		return fmt.Errorf("path is empty"), nil
	}

	if path[0] != '/' {
		return fmt.Errorf("absolute path must start with '/'"), nil
	}

	lastSlash := strings.LastIndex(path, "/")

	parentPath := "/"

	if lastSlash > 0 {
		parentPath = path[:lastSlash]
	}

	err, parent := fs.ResolvePath(parentPath)

	if err != nil {
		return err, nil
	}

	if !parent.IsDirectory() {
		return fmt.Errorf("parent is not a directory"), nil
	}

	return nil, parent.(*domain.Folder)
}

func ExtractName(path string) string {
	lastSlash := strings.LastIndex(path, "/")

	return path[lastSlash+1:]
}

// ResolvePath return the entity in the path
func (fs *FileSystem) ResolvePath(path string) (error, domain.IStorageEntity) {
	if path == "" {
		return fmt.Errorf("path is empty"), nil
	}

	if path[0] != '/' {
		return fmt.Errorf("absolute path must start with '/'"), nil
	}

	if path == "/" {
		return nil, fs.Root
	}

	parts := strings.Split(path[1:], "/")

	var currDir domain.IStorageEntity = fs.Root

	for _, p := range parts {
		if p == "" {
			return fmt.Errorf("invalid path. empty name provided"), nil
		}

		if !currDir.IsDirectory() {
			return fmt.Errorf("path is not a directory"), nil
		}

		child := currDir.(*domain.Folder).GetChild(p)

		if child == nil {
			return fmt.Errorf("child does not exist"), nil
		}

		currDir = child
	}

	return nil, currDir
}
