package main
import ("bufio";"fmt";"net/http";"os";"strings";"time")
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: http-sse <url> [timeout_seconds]"); os.Exit(1) }
	url := os.Args[1]; timeout := 30
	if len(os.Args) > 2 { fmt.Sscanf(os.Args[2], "%d", &timeout) }
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil { fmt.Fprintln(os.Stderr,"Error:",err); os.Exit(1) }
	defer resp.Body.Close()
	scanner := bufio.NewScanner(resp.Body)
	event, data := "", ""
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	timer := time.AfterFunc(time.Duration(timeout)*time.Second, func() { os.Exit(0) })
	defer timer.Stop()
	fmt.Println("[")
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event:") { event = strings.TrimSpace(line[6:]) }
		if strings.HasPrefix(line, "data:") { data = strings.TrimSpace(line[5:]) }
		if line == "" && data != "" {
			if !first { fmt.Println(",") }; first = false
			e := event; if e == "" { e = "message" }
			fmt.Printf(`{"event":"%s","data":%s}`, e, data)
			event, data = "", ""
		}
	}
	fmt.Println("\n]")
}
