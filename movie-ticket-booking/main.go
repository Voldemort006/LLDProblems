package main

import (
	"fmt"
	"movie-ticket-booking/constants"
	"movie-ticket-booking/domains"
	"movie-ticket-booking/services"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	ms := services.NewMoviesService()
	ts := services.NewTheatresService()
	bs := services.NewBookingsService()
	ss := services.NewShowService()

	mbo := services.NewMovieBookingOrchestrator(ms, ts, bs, ss)

	// Create a new theatre
	theatre := &domains.Theatres{
		Id:   1,
		Name: "Grand Cinema",
		City: "New York",
	}

	// Create 10 screens
	for i := 1; i <= 10; i++ {
		screen := &domains.Screens{
			Id:      int64(i),
			Name:    fmt.Sprintf("Screen %d", i),
			Theatre: theatre,
		}

		// Create seats: A-Z rows, 20 seats per row
		for rowChar := 'A'; rowChar <= 'Z'; rowChar++ {
			rowLabel := string(rowChar)
			for seatNum := 1; seatNum <= 20; seatNum++ {
				seat := &domains.Seats{
					Id:     int64(i*10000 + (int(rowChar)-'A')*100 + seatNum),
					Row:    rowLabel,
					Number: seatNum,
					Price:  10.0, // Default price
				}
				screen.Seats = append(screen.Seats, seat)
			}
		}
		theatre.Screens = append(theatre.Screens, screen)
	}

	mbo.AddTheatre(theatre)

	fmt.Printf("Created theatre: %s with %d screens\n", theatre.Name, len(theatre.Screens))

	for _, s := range theatre.Screens {
		fmt.Printf("  %s has %d seats\n", s.Name, len(s.Seats))
	}

	seatStatus := make(map[*domains.Seats]string)
	for _, seat := range theatre.Screens[0].Seats {
		seatStatus[seat] = constants.VACANT
	}

	show := &domains.Shows{
		Id: 1,
		Movie: &domains.Movies{
			Id:      10,
			Name:    "Jab We Met",
			RunTime: 30,
		},
		From:       "10:30",
		To:         "11:30",
		Screen:     theatre.Screens[0],
		SeatStatus: seatStatus,
	}

	err := mbo.AddShowToTheatre(theatre, show)

	_, booking := mbo.CreateBooking("123", theatre.Screens[0].Seats[0:2], show, theatre)

	fmt.Printf("this is booking: %+v \n", booking)

	mbo.CancelBooking(booking)

	err, booking = mbo.CreateBooking("123", theatre.Screens[0].Seats[0:2], show, theatre)

	fmt.Printf("this is booking 2: %+v \n", booking)

	fmt.Printf("Error is %+v:\n", err)

}
