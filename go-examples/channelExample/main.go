package main

import (
	"fmt"
	"time"
)

func main() {
	// Create an unbuffered channel of type int.
	// Unbuffered channels block until both a sender and a receiver are ready.
	messages := make(chan int)

	// Start a goroutine that sends a value to the channel.
	go func() {
		fmt.Println("Sender: Sending 42 to the channel...")
		messages <- 42 // Send the integer 42 to the 'messages' channel
		fmt.Println("Sender: 42 sent.")
	}()

	// In the main goroutine, receive a value from the channel.
	fmt.Println("Receiver: Waiting to receive from the channel...")
	value := <-messages // Receive a value from the 'messages' channel
	fmt.Printf("Receiver: Received %d from the channel.\n", value)

	// Demonstrate channel synchronization by waiting for a goroutine to finish.
	done := make(chan bool) // Create a channel to signal completion

	go func() {
		fmt.Println("Worker: Starting work...")
		time.Sleep(time.Second) // Simulate some work
		fmt.Println("Worker: Work finished.")
		done <- true // Signal that the worker is done
	}()

	fmt.Println("Main: Waiting for worker to finish...")
	<-done // Block until a value is received on the 'done' channel
	fmt.Println("Main: Worker finished, program exiting.")
}
