package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	// Target: httpbin.org (echoes back request details)
	target, _ := url.Parse("https://httpbin.org")

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host

			// Inject a credential header (this is the pattern your proxy will use)
			req.Header.Set("X-Injected-Key", "sk-secret-12345")
			req.Header.Set("X-Proxy-By", "go-course-proxy")

			log.Printf("Proxying: %s %s%s", req.Method, req.URL.Host, req.URL.Path)
		},
	}

	// Try: curl http://localhost:8080/headers
	// httpbin.org/headers echoes back all request headers — you'll see your injected ones
	http.Handle("/", proxy)

	fmt.Println("Reverse proxy on :8080 → httpbin.org")
	fmt.Println("Try: curl http://localhost:8080/headers")
	fmt.Println("You should see X-Injected-Key in the response!")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
