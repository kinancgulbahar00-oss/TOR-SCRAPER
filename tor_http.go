package main

import (
	"context" //timeout,iptal ve kontrol icin
	"net" //net.Conn tipi icin
	"net/http" //HTTP clienet ve transport
	"time" //Request timeout

	"golang.org/x/net/proxy" //SOCKS5(Tor) baglantisi
)

func NewTorHTTPClient() (*http.Client, error) {
	dialer, err := proxy.SOCKS5(
		"tcp",
		"127.0.0.1:9150", // Tor Browser
		nil,
		proxy.Direct,
	)
	if err != nil {
		return nil, err
	}

	//tor'a bagli izole bir HTTP client uretir

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.Dial(network, addr)
		},
		DisableKeepAlives: true,
	}

	//	TCP-SOCKS5-TOR-INTERNET

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
	//HTTP CLIENT OLUSTURMA

	return client, nil
}
//TOR uzerinden gercekten erisilebilirmi
func TorHTTPCheck(url string) error {
	client, err := NewTorHTTPClient()
	if err != nil {
		return err
	}

	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	Log("INFO", "HTTP check OK -> "+url+" Status: "+resp.Status)
	return nil
}
