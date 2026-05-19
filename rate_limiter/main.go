package main

import (
	"fmt"
	"rate_limiter/domains"
	"rate_limiter/services"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	a := services.NewRateLimiter(&domains.RateLimitingConfigs{
		Endpoint:  "/search",
		Algorithm: "TOKEN_BUCKET",
	})

	clientId := "1234"

	ch := make(chan []int)

	for i := 1; i <= 2000; i++ {
		go func(iter int, clientId string) {
			fmt.Println(iter, a.CheckRateLimits("1234", "/search"))
			ch <- []int{iter}
		}(i, clientId)
	}

	for i := 1; i <= 2000; i++ {
		<-ch
	}

}
