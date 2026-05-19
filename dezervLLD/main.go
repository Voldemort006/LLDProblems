package main

import (
	"dezervLLD/constants"
	"dezervLLD/service"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	mandateService := service.NewMandateService()
	transactionService := service.NewTransactionService()

	paymentService := service.NewPaymentService(mandateService, transactionService)

	job := service.NewTransactionExecutionJob(transactionService, paymentService)

	fmt.Println("hell yeah")
	go job.Execute()

	paymentService.CreateMandate(constants.CARD, "pgMandateId-"+strconv.Itoa(rand.Int()),
		time.Now().Add(10*time.Millisecond), "userId"+strconv.Itoa(rand.Int()), 100)

	select {}
}
