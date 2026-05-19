package main

import (
	"fmt"
	"in-memory-queue/apperror"
	"in-memory-queue/domain"
	"in-memory-queue/service"
	"in-memory-queue/utils"
	"time"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	userService := service.NewUserService()
	notificationService := service.NewNotificationService()

	notificationOrchestrator := service.NewNotificationOrchestrator(userService, notificationService)

	user1 := notificationOrchestrator.AddUser()
	user2 := notificationOrchestrator.AddUser()

	notificationOrchestrator.AddNotification("hello world", []utils.NotificationChannel{utils.EMAIL, utils.CONSOLELOG}, []*domain.User{user1, user2})

	// validation failed
	_, err := notificationOrchestrator.AddNotification("", []utils.NotificationChannel{utils.EMAIL, utils.CONSOLELOG}, []*domain.User{user1, user2})

	appErr, ok := apperror.As(err)
	if ok {
		fmt.Println("some error:", appErr.IsRetryable)
	}
	//var appErr *apperror.AppError
	//fmt.Println(errors.As(err, &appErr))
	//
	//fmt.Println("this is app error:", appErr.IsRetryable)
	time.Sleep(1 * time.Second)
}
