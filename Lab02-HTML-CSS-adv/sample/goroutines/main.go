package main 

import ( 
"fmt" 
"time" 
) 

// Regular function 
func printNumbers() { 
    for i := 1; i <= 5; i++ { 
        fmt.Printf("Number: %d\n", i) 
        time.Sleep(500 * time.Millisecond) 
    } 
} 
 
func printLetters() { 
    letters := []string{"A", "B", "C", "D", "E"} 
    for _, letter := range letters { 
        fmt.Printf("Letter: %s\n", letter) 
        time.Sleep(500 * time.Millisecond) 
    } 
} 
 
func main() { 
    // WITHOUT goroutines (runs one after another) 
    // fmt.Println("=== Without Goroutines ===") 
    // start := time.Now() 
     
    // printNumbers() 
    // printLetters() 
     
    // fmt.Printf("Time: %s\n\n", time.Since(start)) 
     
    // WITH goroutines (runs at the same time) 
    fmt.Println("=== With Goroutines ===") 
    start := time.Now() 
     
    go printNumbers()  // Add 'go' to run concurrently 
    go printLetters()  // Add 'go' to run concurrently 
     
    time.Sleep(3 * time.Second)  // Wait for them to finish 
    fmt.Printf("Time: %s\n", time.Since(start)) 
}