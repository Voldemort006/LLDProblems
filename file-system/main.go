package main

import (
	"file-system/service"
	"fmt"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	fs := service.NewFileSystem()

	folder, _ := fs.CreateFolder("/home")

	fmt.Println(folder.GetName())

	file, _ := fs.CreateFile("/home/abc.txt", "first file")

	fmt.Println(file.GetName(), file.GetContent())

	fs.Rename("/home/abc.txt", "def.txt")

	fs.List("/home")

	//fs.Delete("/home/def.txt")

	fmt.Println("-----")

	fs.List("/home")

	fs.CreateFile("/testing.tx", "some content")

	fmt.Println("******")

	fs.List("/")

	e := fs.Move("/testing.tx", "/home/testing.tx")

	fmt.Println("this is error : ", e)

	fmt.Println("******/////")

	fs.List("/")

	fmt.Println("/////******")

	fs.List("/home")

}
