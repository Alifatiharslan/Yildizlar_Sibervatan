# CTI Web Scraper - Masaüstü Uygulaması

Siber Tehdit İstihbaratı (CTI) veri toplama için tasarlanmış basit ve güvenilir Go tabanlı web kazıyıcı. Bu araç HTML içeriği alır, tam sayfa ekran görüntüsü yakalar ve web sayfalarından tüm URL'leri çıkarır.

## Özellikler

✅ **Kullanıcı Dostu Arayüz** - Modern GUI ile kolay kullanım  
✅ **HTML Toplama** - Herhangi bir URL'den ham HTML içeriğini alır ve kaydeder  
✅ **Tam Sayfa Ekran Görüntüsü** - Tüm web sayfasını yakalar (sadece görünür alan değil)  
✅ **URL Çıkarma** - HTML'i ayrıştırır ve tüm bağlantıları çıkarır (href ve src özellikleri)  
✅ **Hata Yönetimi** - Ağ, HTTP ve doğrulama hatalarının düzgün yönetimi  
✅ **Türkçe Arayüz** - Tüm mesajlar Türkçe

## Gereksinimler

- **Windows 10 veya üstü**
- **Google Chrome** veya **Chromium** (ekran görüntüsü özelliği için)

## Kurulum

### Hazır EXE Kullanımı

1. `cti-scraper.exe` dosyasını indirin
2. Çift tıklayarak çalıştırın
3. URL girin ve "Taramayı Başlat" butonuna tıklayın

### Kaynak Koddan Derleme

```bash
# Bağımlılıkları yükle
go mod tidy

# EXE olarak derle (konsolsuz)
go build -ldflags "-H windowsgui" -o cti-scraper.exe main.go
```

## Kullanım

1. **Uygulamayı Başlat**: `cti-scraper.exe` dosyasına çift tıklayın
2. **URL Girin**: Metin kutusuna hedef URL'yi yazın (örn: `https://example.com`)
3. **Taramayı Başlat**: Yeşil butona tıklayın
4. **Sonuçları Görün**: İlerleme çubuğu ve sonuçlar arayüzde görünecek

## Çıktı Dosyaları

Kazıyıcıyı çalıştırdıktan sonra şu dosyaları bulacaksınız:

| Dosya | Açıklama |
|-------|----------|
| `output.html` | Sayfanın ham HTML içeriği |
| `screenshot.png` | Web sitesinin tam sayfa ekran görüntüsü |
| `links.txt` | Sayfadan çıkarılan tüm URL'lerin listesi |

## Ekran Görüntüsü

Uygulama açıldığında şu özellikleri göreceksiniz:

- 🔍 **Başlık Alanı**: CTI Web Scraper logosu
- 📝 **URL Girişi**: Hedef URL için metin kutusu
- ▶️ **Başlat Butonu**: Taramayı başlatır
- 📊 **İlerleme Çubuğu**: İşlem durumunu gösterir
- 📋 **Sonuç Alanı**: Bulunan URL'ler ve işlem sonuçları

## Hata Mesajları

| Hata | Açıklama |
|------|----------|
| Host bulunamadı | DNS çözümlemesi başarısız |
| Bağlantı reddedildi | Sunucu bağlantıyı reddetti |
| Zaman aşımı | Sunucu zamanında yanıt vermedi |
| Erişim yasaklandı (403) | Sunucu erişimi engelliyor |
| Sayfa bulunamadı (404) | Sayfa mevcut değil |
| Sunucu hatası (500) | Dahili sunucu hatası |

## Mimari

```
main.go
├── GUI Bileşenleri (Fyne)
│   ├── URL Giriş Alanı
│   ├── Başlat/Temizle Butonları
│   ├── İlerleme Çubuğu
│   └── Sonuç Metin Alanı
├── Tarama Fonksiyonları
│   ├── validateURL()     # URL doğrulama
│   ├── fetchHTML()       # HTTP isteği
│   ├── saveToFile()      # Dosya kaydetme
│   ├── captureScreenshot() # chromedp ile ekran görüntüsü
│   └── extractURLs()     # URL çıkarma
└── Yardımcı Fonksiyonlar
    ├── updateStatus()    # Durum güncelleme
    └── showError()       # Hata gösterme
```

## Sınırlamalar

- **Sadece Statik HTML** - JavaScript çalıştırmaz
- **Tek Sayfa** - Sayfalama veya gezinme desteği yok
- **Kimlik Doğrulama Yok** - Giriş gerektiren sayfaları işlemez
- **Tor Desteği Yok** - Standart HTTP bağlantıları kullanır

## Lisans

MIT Lisansı - Detaylar için [LICENSE](LICENSE) dosyasına bakın.

## Katkıda Bulunma

Katkılarınızı bekliyoruz! Pull Request göndermekten çekinmeyin.
