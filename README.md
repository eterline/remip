
# RemIP

Some ip parsing http implementation


## Usage

#### With default registry
```go
func main() {
	rip, err := remip.NewRemIPHeaders(
        remip.DefaultRegistry,
        remip.MustParseTrusted("10.0.0.0/8")...)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		info := rip.ClientLookup(r)

		fmt.Fprintf(w, "Client IP: %s\n", info.ClientIP())
		fmt.Fprintf(w, "From header: %s\n", info.From())
		fmt.Fprintf(w, "Proxied: %v\n", info.Proxy())
		fmt.Fprintf(w, "Trusted: %v\n", info.Trusted())

		if info.Proxy() {
			fmt.Fprintf(w, "Proxy chain:\n")
			for _, ip := range info.ProxyChain() {
				fmt.Fprintf(w, " - %s\n", ip)
			}
		}
	})

	log.Println("server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

#### With custom header parser
```go
func parseXForwardedFor(line string) (netip.Addr, []netip.Addr, bool) {
	parts := strings.Split(line, ",")

	var chain []netip.Addr

	for _, p := range parts {
		ipStr := strings.TrimSpace(p)

		ip, err := netip.ParseAddr(ipStr)
		if err != nil {
			return netip.Addr{}, nil, false
		}

		chain = append(chain, ip)
	}

	if len(chain) == 0 {
		return netip.Addr{}, nil, false
	}

	return chain[0], chain, true
}

func main() {
	reg := map[string]remip.HeaderParseFunc{
		"X-Forwarded-For": parseXForwardedFor,
	}

	rip, err := remip.NewRemIPHeaders(reg, remip.MustParseTrusted("10.0.0.0/8")...)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		info := rip.ClientLookup(r)

		fmt.Fprintf(w, "Client IP: %s\n", info.ClientIP())
		fmt.Fprintf(w, "From header: %s\n", info.From())
		fmt.Fprintf(w, "Proxied: %v\n", info.Proxy())
		fmt.Fprintf(w, "Trusted: %v\n", info.Trusted())

		if info.Proxy() {
			fmt.Fprintf(w, "Proxy chain:\n")
			for _, ip := range info.ProxyChain() {
				fmt.Fprintf(w, " - %s\n", ip)
			}
		}
	})

	log.Println("server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```


## License

[MIT](https://choosealicense.com/licenses/mit/)

