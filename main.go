// http-bench: Basit, eşzamanlı bir HTTP yük test aracı.
//
// Belirli sayıda eşzamanlı işçi (worker) kullanarak bir URL'e istek
// gönderir, sonuçları (başarı/hata oranı, gecikme dağılımı, istek/saniye)
// özetler. Apache Bench (ab) veya wrk'ye hafif, bağımlılıksız bir
// alternatif olarak tasarlanmıştır — tek bir Go dosyası, harici paket
// gerektirmez.
//
// Kullanım:
//
//	go run main.go -url http://localhost:8080 -n 1000 -c 50
//	go run main.go -url http://localhost:8080 -duration 10s -c 20
//	go build -o http-bench && ./http-bench -url http://example.com -n 500 -c 10
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	statusCode int
	duration   time.Duration
	err        error
}

func main() {
	url := flag.String("url", "", "Test edilecek URL (zorunlu)")
	numRequests := flag.Int("n", 100, "Toplam istek sayısı")
	concurrency := flag.Int("c", 10, "Eşzamanlı işçi (worker) sayısı")
	duration := flag.Duration("duration", 0, "Süre bazlı test (örn. 10s); verilirse -n göz ardı edilir")
	method := flag.String("method", "GET", "HTTP metodu")
	timeout := flag.Duration("timeout", 10*time.Second, "İstek zaman aşımı")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "Hata: -url parametresi zorunludur.")
		fmt.Fprintln(os.Stderr, "Örnek: http-bench -url http://localhost:8080 -n 1000 -c 50")
		os.Exit(1)
	}

	client := &http.Client{Timeout: *timeout}
	bufferSize := *numRequests + 1000
	if *duration > 0 {
		bufferSize = *concurrency * 1000 // Süre bazlı modda istek sayısı önceden bilinmez
	}
	results := make(chan result, bufferSize)

	fmt.Printf("Hedef: %s\n", *url)
	fmt.Printf("Eşzamanlılık: %d\n", *concurrency)

	// Sonuçları işlemek için ayrı bir goroutine başlat — bu, worker'ların
	// kanal dolduğunda bloke olup 'stop' sinyalini hiç görememesini önler.
	collected := make(chan []result, 1)
	go func() {
		var all []result
		for r := range results {
			all = append(all, r)
		}
		collected <- all
	}()

	startTime := time.Now()

	if *duration > 0 {
		fmt.Printf("Süre: %s\n\n", *duration)
		runDurationBased(client, *url, *method, *concurrency, *duration, results)
	} else {
		fmt.Printf("Toplam istek: %d\n\n", *numRequests)
		runCountBased(client, *url, *method, *concurrency, *numRequests, results)
	}

	totalElapsed := time.Since(startTime)
	close(results)

	allResults := <-collected
	summarizeResults(allResults, totalElapsed)
}

func runCountBased(client *http.Client, url, method string, concurrency, n int, results chan<- result) {
	var wg sync.WaitGroup
	jobs := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				results <- doRequest(client, url, method)
			}
		}()
	}
	wg.Wait()
}

func runDurationBased(client *http.Client, url, method string, concurrency int, duration time.Duration, results chan<- result) {
	var wg sync.WaitGroup
	stop := make(chan struct{})

	go func() {
		time.Sleep(duration)
		close(stop)
	}()

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					results <- doRequest(client, url, method)
				}
			}
		}()
	}
	wg.Wait()
}

func doRequest(client *http.Client, url, method string) result {
	start := time.Now()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return result{err: err, duration: time.Since(start)}
	}

	resp, err := client.Do(req)
	elapsed := time.Since(start)

	if err != nil {
		return result{err: err, duration: elapsed}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) // Gövdeyi tüket, bağlantıyı yeniden kullanılabilir yap

	return result{statusCode: resp.StatusCode, duration: elapsed}
}

func summarizeResults(allResults []result, totalElapsed time.Duration) {
	var durations []time.Duration
	statusCounts := make(map[int]int64)
	var errorCount int64
	var totalCount int64

	for _, r := range allResults {
		totalCount++
		if r.err != nil {
			errorCount++
			continue
		}
		durations = append(durations, r.duration)
		statusCounts[r.statusCode]++
	}

	if len(durations) == 0 {
		fmt.Println("Hiçbir başarılı istek tamamlanamadı.")
		return
	}

	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })

	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	mean := sum / time.Duration(len(durations))

	p50 := percentile(durations, 50)
	p90 := percentile(durations, 90)
	p99 := percentile(durations, 99)
	min := durations[0]
	max := durations[len(durations)-1]

	rps := float64(totalCount) / totalElapsed.Seconds()

	fmt.Println("--- Sonuçlar ---")
	fmt.Printf("Toplam süre:       %s\n", totalElapsed.Round(time.Millisecond))
	fmt.Printf("Toplam istek:      %d\n", totalCount)
	fmt.Printf("Başarılı:          %d\n", int64(len(durations)))
	fmt.Printf("Hatalı:            %d\n", errorCount)
	fmt.Printf("İstek/saniye:      %.1f\n", rps)
	fmt.Println()
	fmt.Println("--- Gecikme Dağılımı ---")
	fmt.Printf("Min:    %s\n", min.Round(time.Microsecond))
	fmt.Printf("Ortalama: %s\n", mean.Round(time.Microsecond))
	fmt.Printf("p50:    %s\n", p50.Round(time.Microsecond))
	fmt.Printf("p90:    %s\n", p90.Round(time.Microsecond))
	fmt.Printf("p99:    %s\n", p99.Round(time.Microsecond))
	fmt.Printf("Max:    %s\n", max.Round(time.Microsecond))
	fmt.Println()
	fmt.Println("--- HTTP Durum Kodları ---")
	for code, count := range statusCounts {
		fmt.Printf("  %d: %d\n", code, count)
	}

	if errorCount > 0 {
		fmt.Printf("\nUyarı: %d istek hata verdi (zaman aşımı, bağlantı reddi vb.)\n", errorCount)
	}
}

func percentile(sortedDurations []time.Duration, p float64) time.Duration {
	if len(sortedDurations) == 0 {
		return 0
	}
	index := int(float64(len(sortedDurations)-1) * p / 100.0)
	return sortedDurations[index]
}
