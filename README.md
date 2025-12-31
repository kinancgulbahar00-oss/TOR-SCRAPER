
1. Proje Tanımı

Thor’un Scraper’i, Tor ağı üzerinden .onion adreslerini anonim şekilde tarayabilen, hedef sitelerin erişilebilirliğini kontrol eden ve görsel kanıt (screenshot) üreten bir Dark Web forum tarama (scraping) aracıdır.
Bu proje, siber tehdit istihbaratı (Cyber Threat Intelligence – CTI) süreçlerinde yer alan Collection (Toplama) ve Automation (Otomasyon) fazlarını uygulamalı olarak öğretmeyi amaçlamaktadır.
Uygulama, hem HTTP seviyesinde anonim erişim hem de tarayıcı seviyesinde görsel doğrulama sağlayacak şekilde tasarlanmıştır.

2. Projenin Amacı

Bu projenin temel hedefleri:
Tor ağı üzerinden anonim HTTP istekleri atabilmek
Çok sayıda .onion adresini tek bir araçla tarayabilmek
Aktif / pasif siteleri loglayarak raporlayabilmek
IP sızıntısını önlemek için özel http.Transport ve http.Client kullanmak
Erişilebilir siteler için ekran görüntüsü (screenshot) alarak kanıt üretmek
Go (Golang) diliyle modüler ve genişletilebilir bir CTI aracı geliştirmek

3. Kullanılan Teknolojiler
   | Bileşen                | Açıklama                                      |
| ---------------------- | --------------------------------------------- |
| Go (Golang)            | Ana programlama dili                          |
| Tor Network            | Anonim trafik yönlendirme                     |
| SOCKS5 Proxy           | Tor ağına bağlantı                            |
| net/http               | HTTP istekleri                                |
| http.Transport         | IP sızıntısını önlemek için özel yapılandırma |
| chromedp               | Headless Chrome ile screenshot alma           |
| golang.org/x/net/proxy | SOCKS5 proxy desteği                          |


4. Mimari Tasarım

Proje iki katmanlı anonimlik yaklaşımı kullanır:

4.1 HTTP Katmanı 
net/http kullanılarak özel http.Transport oluşturulmuştur
Tüm HTTP istekleri Tor SOCKS5 proxy üzerinden yönlendirilir
Varsayılan transport bilinçli olarak kullanılmaz
Amaç: IP sızıntısını tamamen engellemek

4.2 Tarayıcı Katmanı (Görsel Kanıt)
chromedp kullanılarak Tor üzerinden çalışan headless Chrome başlatılır
Her hedef site için tam ekran görüntüsü (Full Screenshot) alınır
Screenshot’lar raporlamada kanıt olarak kullanılır

5. Proje Klasör Yapısı
tor_scraper/
│
├── go.mod
├── go.sum
├── main.go          # Menü ve kontrol merkezi
├── scraper.go       # Screenshot işlemleri (chromedp)
├── tor_http.go      # Özel http.Transport + http.Client
├── targets.go       # Hedef .onion listesi
├── logger.go        # Loglama sistemi
│
└── output/
    ├── screenshots/ # Alınan ekran görüntüleri
    └── scan_report.log


6. Kurulum ve Çalıştırma
 
6.1 Gereksinimler
Go 1.22 veya üzeri
Tor Browser (çalışır durumda)
Windows / Linux

6.2 Bağımlılıkların Kurulması
go mod tidy

6.3 Programı Çalıştırma
go run .

7. Kullanım

Program çalıştırıldığında kullanıcıya menü tabanlı bir arayüz sunulur:
=== Dark Web Forum Scraper ===

1. TorLinks
2. HeLL Forum
3. BreakingBad
...
99. Scrape all forums
0. Exit
------------------------------------- ------
Kullanıcı tek bir forum seçebilir
Ya da tüm forumları otomatik taratabilir
Her işlem loglanır ve sonuçlar dosya sistemine kaydedilir

8. Çıktılar
8.1 Log Dosyası

output/scan_report.log

Örnek:
[INFO] Scraping: BreakingBad
[INFO] HTTP check OK -> Status: 200 OK
[SUCCESS] BreakingBad -> Screenshot saved

Bu loglar sayesinde:
Hangi sitelerin aktif olduğu
Hangi sitelerin erişilemediği
Hata türleri net bir şekilde görülebilir.

8.2 Ekran Görüntüleri

output/screenshots/

Her başarılı erişim için .png formatında screenshot oluşturulur
Bu görüntüler rapor ve sunumlarda kanıt olarak kullanılabilir

9. IP Sızıntısı Önleme

Bu projede IP sızıntısını önlemek için:
Varsayılan http.DefaultClient kullanılmamıştır
Özel http.Transport yapılandırılmıştır
Tüm HTTP istekleri Tor SOCKS5 proxy üzerinden yapılmıştır
Tarayıcı trafiği de ayrıca Tor proxy’ye yönlendirilmiştir
Bu sayede hem HTTP hem de tarayıcı seviyesinde anonimlik sağlanmıştır.

10. Karşılaşılan Durumlar

Bazı .onion adresleri zaman zaman erişilemez olabilir
Tor devresi ilk istekte başarısız olabilir
chromedp bazı CDP event’lerini log olarak yazabilir (zararsızdır)
Bu durumlar Tor ağının doğası gereği normaldir ve programın çalışmasını engellemez.



11. Sonuç

Bu proje ile:
Tor ağı üzerinden anonim veri toplama
Go ile ağ tabanlı otomasyon geliştirme
CTI süreçlerine uygun araç tasarımı
konularında pratik deneyim kazanılmıştır.



