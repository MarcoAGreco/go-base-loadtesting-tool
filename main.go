package main

import (
	"fmt"
	"loadtest/pkg/utils"
	"net/http"
	"sync"
	"time"
)

var URLS = []string{"https://example.com"}

const MAX_VUSERS = 10
const RAMP_UP_TIME_S = 5
const TEST_DURATION_S = 5

type WorkerData struct {
	urls       []string
	succes     []int
	errors     []int
	ts         []time.Duration
	shouldStop bool
	mu         *sync.Mutex
	cbChannel  chan bool
}

func work(wd *WorkerData, id int) {
	defer func() {
		fmt.Printf("[%s] VU %d stopping\n", utils.GetTs(), id)
		wd.cbChannel <- true
	}()

	for {
		wd.mu.Lock()
		if wd.shouldStop {
			return
		}
		wd.mu.Unlock()
		for _, url := range wd.urls {

			ts1 := time.Now()
			resp, err := http.Get(url)
			if err == nil {
				resp.Body.Close()
			}
			ts2 := time.Now()

			wd.mu.Lock()
			wd.ts = append(wd.ts, ts2.Sub(ts1))
			if err != nil || resp.StatusCode != 200 {
				wd.errors = append(wd.errors, id)
			} else {
				wd.succes = append(wd.succes, id)
			}
			wd.mu.Unlock()
		}
	}
}

func main() {
	fmt.Printf("[%s] Load test starting for %s with max %d users ramping up over %d seconds.\n\tAdding %d VUs each second for %d seconds\n",
		utils.GetTs(), URLS, MAX_VUSERS, RAMP_UP_TIME_S, MAX_VUSERS/RAMP_UP_TIME_S, RAMP_UP_TIME_S)
	stepSize := max(MAX_VUSERS/RAMP_UP_TIME_S, 1)
	vus := 0
	mutex := sync.Mutex{}
	c := make(chan bool)
	wd := &WorkerData{URLS, make([]int, 0, 500), make([]int, 0, 500), make([]time.Duration, 0, 500), false, &mutex, c}

	for vus <= MAX_VUSERS {
		fmt.Printf("[%s] Current VUS: %d\r", utils.GetTs(), vus)
		time.Sleep(time.Duration(1) * time.Second)
		for i := 0; i < stepSize; i++ {
			go work(wd, vus+i+1)
		}
		vus += stepSize
	}
	fmt.Printf("\n[%s] Reached max VUs: %d. Running test for %d seconds...\n", utils.GetTs(), MAX_VUSERS, TEST_DURATION_S)
	time.Sleep(time.Duration(TEST_DURATION_S) * time.Second)
	mutex.Lock()
	wd.shouldStop = true
	mutex.Unlock()

	// Wait for child process to end
	for i := 0; i < MAX_VUSERS; i++ {
		<-wd.cbChannel
	}

	fmt.Printf("[%s] Test completed. Total Success: %d, Total Errors: %d\n", utils.GetTs(), len(wd.succes), len(wd.errors))
	fmt.Printf("[%s] Failure Rate: %.2f%%\n", utils.GetTs(), float64(len(wd.errors))/float64(len(wd.succes)+len(wd.errors))*100)
	fmt.Printf("[%s] TPS results: %.2f\n", utils.GetTs(), float64(len(wd.succes)+len(wd.errors))/float64(TEST_DURATION_S+RAMP_UP_TIME_S))
	fmt.Printf("[%s] -- RUN RESULTS -- \n\tAverage duration: %s\n\t p50: %s\n\t p95: %s\n\t p99: %s\n", utils.GetTs(),
		utils.GetDurationAvg(wd.ts),
		utils.GetDurationPercentile(wd.ts, 50),
		utils.GetDurationPercentile(wd.ts, 95),
		utils.GetDurationPercentile(wd.ts, 99))

}
