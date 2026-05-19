package main

import (
	"fmt"
	"meeting-scheduler/Services"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	mss := Services.NewMeetingSchedulerService(2, 1)

	meeting := mss.ScheduleMeeting(1, "1000", 60)
	fmt.Println("1st meeting: ", meeting.Id)
	meeting = mss.ScheduleMeeting(1, "1300", 60)
	fmt.Println("2nd meeting: ", meeting.Id)

	meeting = mss.ScheduleMeeting(1, "1000", 60)
	fmt.Println("3rd meeting: ", meeting.Id)
	meeting = mss.ScheduleMeeting(1, "1200", 120)
	fmt.Println("4th meeting: ", meeting.Id)

	meeting = mss.ScheduleMeeting(1, "1100", 60)

	fmt.Println("5th meeting: ", meeting)

	meeting = mss.ScheduleMeeting(1, "1000", 60)

	fmt.Println(meeting)

	mss.PrintMeetingRoomTemporal()

	ch := make(chan int)

	fmt.Println("<><><><><><")

	mss.PrintMeetingRoomTemporal()

	<-ch
}
