package main 
import "fmt" 
 
func sendMessage(ch chan string) { 
    ch <- "Hello from goroutine!"  // Send to channel 
} 
 
func main() { 
    // Create a channel 
    messageChan := make(chan string) 
     
    // Send message in goroutine 
    go sendMessage(messageChan) 
     
    // Receive message 
    message := <-messageChan  // Receive from channel 
    fmt.Println("Received:", message) 
} 