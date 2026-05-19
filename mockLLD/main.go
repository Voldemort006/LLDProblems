package main

import (
	"fmt"
	"mockLLD/domain"
	"mockLLD/service"
	"time"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	rs := service.NewRateLimitService()

	rs.AddRateLimitConfig("12", &domain.RateLimitConfig{
		AllowedReqPerSec: 10,
		Name:             "FixedWindow", // make this as constant enum
	})

	rs.AddRateLimitConfig("13", &domain.RateLimitConfig{
		AllowedReqPerSec: 5,
		Name:             "FixedWindow", // make this as constant enum
	})

	for i := 1; i <= 100; i++ {
		go func(iter int) {
			fmt.Printf("userId %+v and iter: %+v and isAllowed: %+v \n", "12", iter, rs.IsAllowed("13"))
		}(i)
	}

	time.Sleep(10 * time.Second)

}
