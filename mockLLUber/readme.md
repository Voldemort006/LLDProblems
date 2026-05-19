Design an in-memory file system that supports creating files and directories,
navigating paths, and basic file operations

// FR:
1. Support cd command
2. Make a directory and make a file
3. Implement change directory
4. Implement ls

Root would be there

Users can create a directory with '/' because '/' is root -> err,
Users can't crate a file/directory inside a file

Scale can be talked later

OOS
4. Support ls/move/delete(delete all inside directions or other ways)/copy/mkdir/create a file
5. Implement concurrency
6. No constraints on how many files and directories inside a directory


Entity
    IFileEntity
    File
    Directory
    Path - string

IFileEntity
 - GetType() - FILE/DIRECTORY
 - GetParent() - IFileEntity
 - GetChildren() - should only be in directory// throw error if called for file
 - ShowContent()
 - 

Services 
    FileSystem - facade
    FileService
    DirectoryService

FileService
    map[fileId]*File

DirectoryService
    map[*directoryId]*Directory
    
GetParent(directoryId) IFileEntity


FileSystem {
    root IFileEntity
    currpath [IFileEntity]
}

ChangeDirectory(path string)
MakeDirectory(path, name string) -> IFileEntity, err if a directory with the same name exists
MakeFile(path, name strign) -> IFileEntity, err
ListContents(path string) -> err


ConvertPathToFileEntity() *IFileEntity


