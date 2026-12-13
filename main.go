package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Result struct {
	URL      string
	Up       bool
	Status   int
	Duration time.Duration
	Err      error
}

const pageHTML = `<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<meta http-equiv="refresh" content="30">
	<title>GoPing Dashboard</title>
	<style>
		body { font-family: sans-serif; max-width: 800px; margin: 40px auto; padding: 0 16px; }
		table { width: 100%; border-collapse: collapse; margin-top: 16px; }
		th, td { text-align: left; padding: 10px; border-bottom: 1px solid #ddd; }
		th { background: #f5f5f5; }
		.up { color: #1a7f37; font-weight: bold; }
		.down { color: #cf222e; font-weight: bold; }
		.muted { color: #666; font-size: 0.9em; }
	</style>
</head>
<body>
	<h1>GoPing Dashboard</h1>
	<p class="muted">Last checked: {{.CheckedAt}} (page refreshes every 30 seconds)</p>
	<table>
		<tr><th>URL</th><th>Status</th><th>Response Time</th><th>Details</th></tr>
		{{range .Results}}
		<tr>
			<td>{{.URL}}</td>
			{{if .Up}}
				<td class="up">🟢 UP</td>
				<td>{{.Duration.Milliseconds}} ms</td>
				<td class="muted">HTTP {{.Status}}</td>
			{{else}}
				<td class="down">🔴 DOWN</td>
				<td>—</td>
				<td class="muted">{{if .Err}}{{.Err}}{{else}}HTTP {{.Status}}{{end}}</td>
			{{end}}
		</tr>
		{{end}}
	</table>
</body>
</html>`

type PageData struct {
	Results   []Result
	CheckedAt string
}

func checkURL(url string) Result {
	client := http.Client{Timeout: 5 * time.Second}
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		return Result{URL: url, Up: false, Err: err, Duration: time.Since(start)}
	}
	defer resp.Body.Close()

	return Result{
		URL:      url,
		Up:       resp.StatusCode >= 200 && resp.StatusCode < 400,
		Status:   resp.StatusCode,
		Duration: time.Since(start),
	}
}

func checkAll(urls []string) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Add(1)
		go func(i int, u string) {
			defer wg.Done()
			results[i] = checkURL(u)
		}(i, url)
	}

	wg.Wait()
	return results
}

func main() {
	urls := os.Args[1:]
	if len(urls) == 0 {
		fmt.Println("Usage: go run . <url1> <url2> ...")
		return
	}

	tmpl := template.Must(template.New("page").Parse(pageHTML))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		data := PageData{
			Results:   checkAll(urls),
			CheckedAt: time.Now().Format("15:04:05"),
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Println("template error:", err)
		}
	})

	fmt.Println("Dashboard running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
