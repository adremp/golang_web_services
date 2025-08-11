package main

import (
	"log"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex

func ExecutePipeline(jobs ...job) {
	if len(jobs) == 0 {
		return
	}

	channels := make([]chan interface{}, len(jobs)+1)
	for i := range channels {
		channels[i] = make(chan interface{}, 10)
	}

	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func(job job, in, out chan interface{}) {
			defer wg.Done()
			defer close(out)
			job(in, out)
		}(j, channels[i], channels[i+1])
	}

	close(channels[0])
	wg.Wait()
}

func SingleHash(in, out chan interface{}) {
	t := time.Now()
	var wg sync.WaitGroup
	for el := range in {
		data, ok := (el).(string)
		if !ok {
			data = strconv.Itoa(el.(int))
		}
		wg.Add(1)
		go func(data string) {
			var wg2 sync.WaitGroup
			sig1 := ""
			sig2 := ""

			wg2.Add(1)
			go func(data string) {
				sig1 = DataSignerCrc32(data)
				wg2.Done()
			}(data)

			wg2.Add(1)
			go func(data string) {
				mu.Lock()
				md5 := DataSignerMd5(data)
				mu.Unlock()
				sig2 = DataSignerCrc32(md5)
				wg2.Done()
			}(data)

			wg2.Wait()
			out <- sig1 + "~" + sig2
			wg.Done()
		}(data)

	}
	wg.Wait()
	log.Println("SingleHash", time.Since(t))
}

func MultiHash(in, out chan interface{}) {
	t := time.Now()
	var wg sync.WaitGroup
	for el := range in {
		wg.Add(1)

		data, ok := el.(string)
		if !ok {
			log.Fatal("MultiHash.(string)")
		}
		log.Println("MultiHash process", el, time.Since(t))

		go func(data string) {
			var wg2 sync.WaitGroup
			var sigMu sync.Mutex
			limit := 6
			resArr := make([]string, limit)

			for i := 0; i < limit; i++ {
				wg2.Add(1)
				go func(idx int, data string) {
					sig := DataSignerCrc32(strconv.Itoa(idx) + data)
					sigMu.Lock()
					resArr[idx] = sig
					sigMu.Unlock()
					wg2.Done()
				}(i, data)
			}

			wg2.Wait()
			out <- strings.Join(resArr, "")
			wg.Done()
		}(data)
	}
	wg.Wait()
	log.Println("MultiHash", time.Since(t))
}

func CombineResults(in, out chan interface{}) {
	t := time.Now()
	res := []string{}

	for el := range in {
		pipeEl, ok := el.(string)
		if !ok {
			log.Fatal("CombineResults.(string)")
		}
		log.Println("CombineResults process", pipeEl)
		res = append(res, pipeEl)
	}
	sort.Strings(res)
	out <- strings.Join(res, "_")
	log.Println("CombineResults", time.Since(t))
}
