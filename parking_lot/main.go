package main

import (
	"fmt"
	"parking_lot/services"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>

	parkingLot := services.NewParkingService()

	err, t := parkingLot.ParkVehicle(123, "Car", "abcd")

	fmt.Printf("first ticket: %+v and first error: %+v\n", t, err)

	//t.Id = rand.Int63()

	//spew.Dump("firstTicket : ", t)

	err, price := parkingLot.UnparkVehicle(t)

	fmt.Printf("unpark vehicle: %+v and error : %+v\n", price, err)

	err, t = parkingLot.ParkVehicle(123, "Car", "abcde")
	//
	fmt.Printf("second card : %+v, t : %+v\n", err, t)
}
