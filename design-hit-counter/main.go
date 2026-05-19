package main

import (
	"design-hit-counter/domain"
	"design-hit-counter/repo"
	"design-hit-counter/service"
	"sync"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	viewCountCh := make(chan string)
	viewCountRepo := repo.NewViewCountRepo()

	vs := service.NewViewCountService(viewCountRepo, viewCountCh)

	viewCountConsumer := service.NewViewCountConsumer(viewCountRepo, viewCountCh, 2)

	go viewCountConsumer.Consume()

	var wg sync.WaitGroup
	wg.Add(1010)

	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			vs.AddPageView(&domain.ViewCountRequest{Endpoint: "/items"})
		}()
	}

	for i := 0; i < 10; i++ {
		go func() {
			defer wg.Done()
			vs.GetAllViews()
		}()
	}

	wg.Wait()
}
