Design in-memory queue, customers need to be notified when a new message arrives

customer is observer

User
   - id
   - notifications []*Notification

AddUser()
ReceiveNotification()

Notification
    - id
    - payload
    - channel -> []string -> convert this to INotificationChannel -> singleton classes here
    - []User

AddNotification()

INotificationChannel
    - SendNotification(notification *Notification)

EmailChannel
    AddNotificationToChannel(notification) -> adds to channel
    SendNotification(notification *notification)

// validate if user exists or not, validate if channel exists or not

First add user into system
Then create notification