Design File System
Design an in-memory file system that supports creating files and directories,
navigating paths, and basic file operations.

So, we need to support:
1. mkdir
2. cd
3. ls
4. rm
5. touch

We will have single root.
Throw error if path doesn't exist
Files should store string content
Scale to tens of thousands of entries in memory

Support rm, move, rename, cat, ls, cd, mkdir

Domains
    1. Directory
    - name
    - childDirectory []*Directory
    - isFile bool
    - path string
    - content string
Service
    - FileSystemService
        Constructor -> Init root 
        var rootDir = *domain.Directory{}
        var currPath = "/"

        - APIs
        a. mkdir(fileName string)
        b. cd(absPath) error -> update currPath
        c. ls()
        d. touch(fileName string)
        e. rm(fileName) error

FileSystem owns the root folder
    root contains any number of folders or files
    files are leaf nodes

FileSystem
    - root *Folder
    + Create File
    + Create Folder
    + Delete File/Folder
    + List contents of a folder
    + Rename files and folders
    + Move files and folders
Constructor creates empty root folder




