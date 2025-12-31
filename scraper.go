package main

import (
	"context"  
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func Scrape(target Target) {
	Log("INFO", "Scraping: "+target.Name)

	// HTTP katmani
	if err := TorHTTPCheck(target.URL); err != nil {
		Log("ERR", target.Name+" -> HTTP check failed: "+err.Error())
		// HTTP fail olsa bile screenshot deniyoruz 
	}

	// Browser katmani (screenshot)
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer("socks5://127.0.0.1:9150"), //chrom trafigi tordan gecer
		chromedp.Flag("headless", true), // arayuz yok
		chromedp.NoFirstRun,   // chrome ilk krululum ekrani cikmaz
		chromedp.NoDefaultBrowserCheck,  // sistemle etkilemezz
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
//chromedp context
	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()
//timeout
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
//screenshot alma
	var buf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(target.URL),
		chromedp.Sleep(8*time.Second),
		chromedp.FullScreenshot(&buf, 90),
	)
//hata kontrolu
	if err != nil {
		Log("ERR", target.Name+" -> "+err.Error())
		return
	}

	filename := sanitize(target.Name) + ".png"
	path := "output/screenshots/" + filename
	os.WriteFile(path, buf, 0644)

	Log("SUCCESS", target.Name+" -> Screenshot saved")
}
 // Dosya sistemini bozan karakterleri temizler
func sanitize(name string) string {
	r := strings.NewReplacer(" ", "_", "|", "", "/", "", ".", "")
	return r.Replace(name)
}
