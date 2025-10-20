package main 
import ( 
	"fmt" 
	"sync" 
	"time" 
) 
func worker(id int, wg *sync.WaitGroup) { 
	defer wg.Done()  // Tell WaitGroup we're done 
	fmt.Printf("Worker %d starting\n", id) 
	time.Sleep(time.Duration(id*100) * time.Millisecond) 
	fmt.Printf("Worker %d done\n", id) 
} 
func main() { 
	fmt.Println("=== WaitGroup Example ===") 
     
    var wg sync.WaitGroup 
     
    for i := 1; i <= 3; i++ { 
        wg.Add(1)  // Add 1 to wait for 
        go worker(i, &wg) 
    } 
     
    wg.Wait()  // Wait for all to finish 
    fmt.Println("All workers completed!") 
} 