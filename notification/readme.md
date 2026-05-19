Notification
 - id
 - payload
 - userId
 - sendAt

NotificationSchedule
 - id
 - notificationId
 - scheduleAt
 - lastAttemptAt
 - nextAttemptAt
 - status - (CREATED/IN_PROGRESS/SUCCESS/FAILED/DEAD)
 - retries
 - channel
 - target
 - idempotency_key
Uniq_key(notificationId_channelId)

This is a classic partial failure problem where the notification may be delivered but DB update fails.

I cannot make send + DB update atomic, so I design for at-least-once delivery.

To prevent duplicate notifications:
1. I generate a deterministic idempotency key using (notificationId + channel)
2. I pass this key to downstream providers so retries don’t create duplicate side effects

If the provider does not support idempotency, I accept occasional duplicates as a tradeoff.

Additionally:
- I track lastAttemptAt to recover stuck IN_PROGRESS tasks
- retries are controlled with backoff