```
package main

import "fmt"

func main() {
	cnp := make(chan func(), 10)
	for i := 0; i < 4; i++ {
		go func() {
			for f := range cnp {
				f()
			}
		}()
	}
	cnp <- func() {
		fmt.Println("HERE1")
	}
	fmt.Println("Hello")
}
```
# Explainition

## 1. Working of the highlighted constructs
```
cnp := make(chan func(), 10)
```
Creates a buffered channel named `cnp` of type `func()` (i.e., no params, no return values). Buffer length is 10 so we can send up to 10 functions before we would have to wait.

```
for i := 0; i < 4; i++ {
	go func() {
		for f := range cnp {
			f()
		}
	}()
}
```

Launches 4 worker goroutines. Each goroutine runs an infinite loop that:
Receives functions from the cnp channel using range and immediately executes each received function by calling f(). Continues until the channel is closed

```
cnp <- func() {
	fmt.Println("HERE1")
}
```
Sends an anonymous function to the channel. This function, when executed by a worker, will print "HERE1" to the console.

## 2. Use-cases of these constructs
These constructs are commonly used in:

* Managing a fixed number of workers to process tasks concurrently

* Executing jobs asynchronously without blocking the main thread

* Spreading computational work across multiple goroutines Web Server Request Handling: Processing HTTP requests concurrently with controlled parallelism


## 3. Significance of the for loop with 4 iterations
```
for i := 0; i < 4; i++ { ... }
```
* This loop starts 4 worker goroutines.

* Each worker keeps waiting for new functions from the channel.

* When it gets a function, it simply calls it (f()).

* The worker will keep running until the channel is closed.

## 4. Significance of make(chan func(), 10)
The channel acts as a task queue.

* With a buffer size of 10:

* You can add up to 10 tasks without blocking.
* It smooths out the difference between a fast producer (main goroutine) and slower consumers (workers).
* Without a buffer, sending a task would block until a worker was ready.


## 5. Why is “HERE1” not getting printed?
Even though we send the "HERE1" task to the channel. The main function ends right after printing "Hello". In Go, when main ends, the program stops—even if worker goroutines are still running. That’s why the worker never gets a chance to actually run the "HERE1" function.

## Fix

You need to make main wait before exiting. Some options:
* Quick hack → time.Sleep(time.Second)
* Proper solution → Use sync.WaitGroup to wait until workers finish.

```
time.Sleep(100 * time.Millisecond)

```
```
var wg sync.WaitGroup
wg.Add(1)
cnp <- func() {
    fmt.Println("HERE1")
    wg.Done()
}
wg.Wait()
```