package main

import (
	"fmt"
	"math/big"
	"sync"
	"time"
)

type Job struct {
	start int64
	end int64
}

func check(err error) {
	if err!=nil {
		panic(err)
	}
}

func timeExecution(start time.Time, name string) {
	elapsed := time.Since(start)
	fmt.Printf("%s took %s\n", name, elapsed)
}

func calculateSum(start, end int64, sums chan int64) {
	sum := int64(0)
	for i := start + 1; i <= end; i++ {
		sum += i
	}
	sums <- sum
}


func main() {

	defer timeExecution(time.Now(), "Sum of numbers with goroutines")
	
	const sumToCalculateUpTo int64 = 1_000_000_000

	var wg sync.WaitGroup
  	var add big.Int	
	sumToCalculateUpToBigInt := big.NewInt(int64(sumToCalculateUpTo))
	sumToCalculateUpToPlusOne := add.Add(sumToCalculateUpToBigInt, big.NewInt(1))
	divisor := sumToCalculateUpToBigInt.Mul(sumToCalculateUpToPlusOne, sumToCalculateUpToBigInt)
	sum := divisor.Div(divisor, big.NewInt(2))
	fmt.Println("Sum of natural numbers1: ", sum)


	const numJobs int64 = 1000000
	sums := make(chan int64, numJobs)


	rng := sumToCalculateUpTo / numJobs
	for j := range numJobs {
		wg.Go(func(){
			start := j * rng
			end := start + rng
			calculateSum(start, end, sums)
		})
	}
	wg.Wait()
	close(sums)

	
	total_sum := big.NewInt(0)
	for sum := range sums {
		total_sum.Add(total_sum, big.NewInt(sum))
	}


	fmt.Println("Sum of natural numbers2: ", total_sum)
	fmt.Printf("real sum is equal to goroutine sum: %v\n", sum.Cmp(total_sum)==0)
}
