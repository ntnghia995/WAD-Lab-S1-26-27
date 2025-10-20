package main 
import "fmt" 

func sendNumbers(ch chan int) { 
    for i := 1; i <= 5; i++ { 
        ch <- i  // Send number 
    } 
    close(ch)  // Important! Close when done 
} 
 
func main() { 
    numberChan := make(chan int) 
     
    go sendNumbers(numberChan) 
     
    // Receive all numbers 
    for num := range numberChan { 
        fmt.Printf("Got: %d\n", num) 
    } 
} 