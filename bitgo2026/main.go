package main

import (
	"bitgo2026/domain"
	"bitgo2026/service"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	notificationService := service.NewNotificationService()
	userService := service.NewUserService()

	logChannelService := service.NewLogChannelService()

	notificationManagerService := service.NewNotificationManager(notificationService, userService)

	notif1 := notificationManagerService.AddNotification("1st notification", "BTC1")

	notificationManagerService.AddNotification("1st notification", "SOL")

	notificationManagerService.AddUser([]string{"BTC"}, []domain.IChannel{
		logChannelService,
	})

	notificationManagerService.PushNotification(notif1)

}
