# ⚡ http-bench

Basit, eşzamanlı bir HTTP yük test aracı. Apache Bench (`ab`) veya
`wrk`'ye hafif, **bağımlılıksız** bir alternatif — tek bir Go dosyası,
hiçbir harici paket gerektirmez.

## Özellikler

- 🔢 Sabit istek sayısı veya **süre bazlı** test modu
- ⚙️ Ayarlanabilir eşzamanlılık (concurrent worker sayısı)
- 📊 Gecikme dağılımı: min, ortalama, p50, p90, p99, max
- 📈 İstek/saniye (RPS) hesabı
- 🚦 HTTP durum kodu dağılımı
- 🔧 Özelleştirilebilir HTTP metodu ve zaman aşımı
- 🪶 Sıfır harici bağımlılık — sadece Go standart kütüphanesi

## Kurulum

```bash
go build -o http-bench .
```

Veya doğrudan çalıştırın:

```bash
go run main.go -url http://localhost:8080
```

## Kullanım

```bash
# 1000 istek, 50 eşzamanlı worker ile
./http-bench -url http://localhost:8080 -n 1000 -c 50

# 10 saniye boyunca sürekli yük testi
./http-bench -url http://localhost:8080 -duration 10s -c 20

# POST isteği ile
./http-bench -url http://localhost:8080/api -method POST -n 200 -c 10

# Daha uzun zaman aşımı ile (yavaş sunucular için)
./http-bench -url http://localhost:8080 -n 500 -timeout 30s
```

| Parametre | Açıklama | Varsayılan |
|---|---|---|
| `-url` | Test edilecek URL (zorunlu) | — |
| `-n` | Toplam istek sayısı | 100 |
| `-c` | Eşzamanlı worker sayısı | 10 |
| `-duration` | Süre bazlı test (örn. `10s`); verilirse `-n` göz ardı edilir | — |
| `-method` | HTTP metodu | GET |
| `-timeout` | İstek zaman aşımı | 10s |

## Örnek çıktı

```
Hedef: http://localhost:8080/
Eşzamanlılık: 50

--- Sonuçlar ---
Toplam süre:       1.433s
Toplam istek:      1000
Başarılı:          1000
Hatalı:            0
İstek/saniye:      697.8

--- Gecikme Dağılımı ---
Min:      1.16ms
Ortalama: 12.4ms
p50:      8.6ms
p90:      24.5ms
p99:      89.2ms
Max:      142ms

--- HTTP Durum Kodları ---
  200: 1000
```

## Nasıl çalışır?

Belirtilen sayıda goroutine (worker) eşzamanlı olarak çalışır, ortak bir
iş kuyruğundan (`-n` modunda) veya bir `stop` sinyali kontrol ederek
(`-duration` modunda) istek göndermeye devam eder. Her isteğin süresi
ölçülür ve sonuçlar ayrı bir goroutine tarafından toplanır — bu, yüksek
istek hacimlerinde worker'ların sonuç kanalının dolması nedeniyle
kilitlenmesini önler. Test bitince gecikme değerleri sıralanır ve
yüzdelik dilimler (p50/p90/p99) hesaplanır.

## Lisans

MIT


---

> Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)
