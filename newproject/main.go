// CTI Web Scraper - GUI Desktop Application
// A reliable Go-based web scraper for Cyber Threat Intelligence data gathering.

package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Config holds the application configuration
type Config struct {
	TargetURL      string
	HTMLOutputFile string
	ScreenshotFile string
	LinksFile      string
	Timeout        time.Duration
	UserAgent      string
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		HTMLOutputFile: "output.html",
		ScreenshotFile: "screenshot.png",
		LinksFile:      "links.txt",
		Timeout:        30 * time.Second,
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

// Global variables for UI components
var (
	statusLabel *widget.Label
	progressBar *widget.ProgressBar
	resultText  *widget.Entry
	urlEntry    *widget.Entry
	startButton *widget.Button
	mainWindow  fyne.Window
)

func main() {
	// Create Fyne application
	myApp := app.New()
	myApp.Settings().SetTheme(theme.DarkTheme())

	mainWindow = myApp.NewWindow("CTI Web Scraper")
	mainWindow.Resize(fyne.NewSize(700, 600))
	mainWindow.CenterOnScreen()

	// Create UI components
	createUI()

	// Show and run
	mainWindow.ShowAndRun()
}

// createUI builds the user interface
func createUI() {
	// Header
	headerLabel := widget.NewLabelWithStyle(
		"🔍 CTI Web Scraper",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	subtitleLabel := widget.NewLabelWithStyle(
		"Cyber Threat Intelligence - Static HTML Collector",
		fyne.TextAlignCenter,
		fyne.TextStyle{Italic: true},
	)

	// URL input
	urlLabel := widget.NewLabel("Hedef URL:")
	urlEntry = widget.NewEntry()
	urlEntry.SetPlaceHolder("https://example.com")
	urlEntry.OnSubmitted = func(s string) {
		startScraping()
	}

	// Start button
	startButton = widget.NewButtonWithIcon("Taramayı Başlat", theme.MediaPlayIcon(), func() {
		startScraping()
	})
	startButton.Importance = widget.HighImportance

	// Progress bar
	progressBar = widget.NewProgressBar()
	progressBar.Hide()

	// Status label
	statusLabel = widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	// Result text area
	resultText = widget.NewMultiLineEntry()
	resultText.SetPlaceHolder("Sonuçlar burada görünecek...")
	resultText.Wrapping = fyne.TextWrapWord
	resultText.SetMinRowsVisible(15)

	// Output folder button
	openFolderBtn := widget.NewButtonWithIcon("Çıktı Klasörünü Aç", theme.FolderOpenIcon(), func() {
		openOutputFolder()
	})

	// Clear button
	clearBtn := widget.NewButtonWithIcon("Temizle", theme.DeleteIcon(), func() {
		urlEntry.SetText("")
		resultText.SetText("")
		statusLabel.SetText("")
		progressBar.SetValue(0)
		progressBar.Hide()
	})

	// Layout
	inputContainer := container.NewBorder(nil, nil, urlLabel, nil, urlEntry)

	buttonContainer := container.NewHBox(
		startButton,
		openFolderBtn,
		clearBtn,
	)

	// Main content
	content := container.NewVBox(
		widget.NewSeparator(),
		headerLabel,
		subtitleLabel,
		widget.NewSeparator(),
		inputContainer,
		container.NewCenter(buttonContainer),
		widget.NewSeparator(),
		progressBar,
		statusLabel,
		widget.NewSeparator(),
		widget.NewLabel("📋 Sonuçlar:"),
		resultText,
	)

	mainWindow.SetContent(container.NewPadded(content))
}

// startScraping initiates the scraping process
func startScraping() {
	targetURL := strings.TrimSpace(urlEntry.Text)

	if targetURL == "" {
		dialog.ShowError(fmt.Errorf("Lütfen bir URL girin"), mainWindow)
		return
	}

	// Validate URL
	if err := validateURL(targetURL); err != nil {
		dialog.ShowError(fmt.Errorf("Geçersiz URL: %v", err), mainWindow)
		return
	}

	// Disable button during scraping
	startButton.Disable()
	progressBar.Show()
	progressBar.SetValue(0)
	resultText.SetText("")

	// Run scraping in goroutine
	go func() {
		config := DefaultConfig()
		config.TargetURL = targetURL

		var results strings.Builder
		results.WriteString(fmt.Sprintf("🎯 Hedef: %s\n\n", targetURL))

		// Step 1: Fetch HTML
		updateStatus("📥 HTML içeriği alınıyor...")
		progressBar.SetValue(0.2)

		htmlContent, err := fetchHTML(config)
		if err != nil {
			showError(fmt.Sprintf("HTML alma hatası: %v", err))
			return
		}
		results.WriteString(fmt.Sprintf("✅ HTML alındı: %d byte\n", len(htmlContent)))

		// Step 2: Save HTML
		updateStatus("💾 HTML dosyaya kaydediliyor...")
		progressBar.SetValue(0.4)

		if err := saveToFile(config.HTMLOutputFile, htmlContent); err != nil {
			showError(fmt.Sprintf("Dosya kaydetme hatası: %v", err))
			return
		}
		results.WriteString(fmt.Sprintf("✅ HTML kaydedildi: %s\n", config.HTMLOutputFile))

		// Step 3: Screenshot
		updateStatus("📸 Ekran görüntüsü alınıyor...")
		progressBar.SetValue(0.6)

		if err := captureScreenshot(config); err != nil {
			results.WriteString(fmt.Sprintf("⚠️ Ekran görüntüsü alınamadı: %v\n", err))
		} else {
			results.WriteString(fmt.Sprintf("✅ Ekran görüntüsü kaydedildi: %s\n", config.ScreenshotFile))
		}

		// Step 4: Extract URLs
		updateStatus("🔗 URL'ler çıkarılıyor...")
		progressBar.SetValue(0.8)

		urls := extractURLs(htmlContent, targetURL)
		results.WriteString(fmt.Sprintf("✅ %d URL bulundu\n", len(urls)))

		if len(urls) > 0 {
			if err := saveURLsToFile(config.LinksFile, urls); err != nil {
				results.WriteString(fmt.Sprintf("⚠️ Linkler kaydedilemedi: %v\n", err))
			} else {
				results.WriteString(fmt.Sprintf("✅ Linkler kaydedildi: %s\n", config.LinksFile))
			}

			results.WriteString("\n📋 Bulunan URL'ler:\n")
			results.WriteString("─────────────────────────────────────\n")
			for i, u := range urls {
				if i >= 30 {
					results.WriteString(fmt.Sprintf("... ve %d tane daha\n", len(urls)-30))
					break
				}
				results.WriteString(fmt.Sprintf("%d. %s\n", i+1, u))
			}
		}

		// Complete
		progressBar.SetValue(1.0)
		updateStatus("✅ Tarama tamamlandı!")

		// Update result text in main thread
		resultText.SetText(results.String())
		startButton.Enable()

		// Show success dialog
		dialog.ShowInformation("Başarılı", "Web sayfası başarıyla tarandı!\n\nDosyalar kaydedildi.", mainWindow)
	}()
}

// updateStatus updates the status label (thread-safe)
func updateStatus(message string) {
	statusLabel.SetText(message)
}

// showError displays an error and re-enables the button
func showError(message string) {
	statusLabel.SetText("❌ " + message)
	resultText.SetText("Hata: " + message)
	startButton.Enable()
	progressBar.Hide()
	dialog.ShowError(fmt.Errorf(message), mainWindow)
}

// openOutputFolder opens the output directory in file explorer
func openOutputFolder() {
	absPath, _ := filepath.Abs(".")
	dialog.ShowInformation("Çıktı Klasörü", fmt.Sprintf("Dosyalar şu klasörde:\n%s", absPath), mainWindow)
}

// validateURL checks if the provided URL is valid
func validateURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("URL boş olamaz")
	}

	// Add scheme if missing
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL ayrıştırılamadı: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL http veya https ile başlamalı")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL geçerli bir host içermeli")
	}

	return nil
}

// fetchHTML retrieves the HTML content from the target URL
func fetchHTML(config *Config) (string, error) {
	client := &http.Client{
		Timeout: config.Timeout,
	}

	req, err := http.NewRequest("GET", config.TargetURL, nil)
	if err != nil {
		return "", fmt.Errorf("istek oluşturulamadı: %w", err)
	}

	req.Header.Set("User-Agent", config.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "tr-TR,tr;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "no such host") {
			return "", fmt.Errorf("host bulunamadı - URL'yi ve internet bağlantınızı kontrol edin")
		}
		if strings.Contains(err.Error(), "connection refused") {
			return "", fmt.Errorf("bağlantı reddedildi - sunucu kapalı olabilir")
		}
		if strings.Contains(err.Error(), "timeout") {
			return "", fmt.Errorf("zaman aşımı - sunucu yanıt vermedi")
		}
		return "", fmt.Errorf("istek başarısız: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusNotFound:
			return "", fmt.Errorf("sayfa bulunamadı (404)")
		case http.StatusForbidden:
			return "", fmt.Errorf("erişim yasaklandı (403)")
		case http.StatusUnauthorized:
			return "", fmt.Errorf("yetkilendirme gerekli (401)")
		case http.StatusInternalServerError:
			return "", fmt.Errorf("sunucu hatası (500)")
		default:
			return "", fmt.Errorf("HTTP hatası: %s (%d)", resp.Status, resp.StatusCode)
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("yanıt okunamadı: %w", err)
	}

	return string(body), nil
}

// saveToFile saves content to a file
func saveToFile(filename string, content string) error {
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("dosya yazılamadı: %w", err)
	}
	return nil
}

// captureScreenshot captures a full-page screenshot using chromedp
func captureScreenshot(config *Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout*2)
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1920, 1080),
		chromedp.UserAgent(config.UserAgent),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	var screenshotBuf []byte

	err := chromedp.Run(browserCtx,
		chromedp.Navigate(config.TargetURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(2*time.Second),
		fullPageScreenshot(&screenshotBuf),
	)
	if err != nil {
		return fmt.Errorf("ekran görüntüsü alınamadı: %w", err)
	}

	if err := os.WriteFile(config.ScreenshotFile, screenshotBuf, 0644); err != nil {
		return fmt.Errorf("ekran görüntüsü kaydedilemedi: %w", err)
	}

	return nil
}

// fullPageScreenshot captures the entire page
func fullPageScreenshot(res *[]byte) chromedp.ActionFunc {
	return func(ctx context.Context) error {
		_, _, _, _, _, contentSize, err := page.GetLayoutMetrics().Do(ctx)
		if err != nil {
			return err
		}

		width, height := int64(contentSize.Width), int64(contentSize.Height)

		if width > 1920 {
			width = 1920
		}
		if height > 16384 {
			height = 16384
		}

		err = emulation.SetDeviceMetricsOverride(width, height, 1.0, false).
			WithScreenOrientation(&emulation.ScreenOrientation{
				Type:  emulation.OrientationTypePortraitPrimary,
				Angle: 0,
			}).Do(ctx)
		if err != nil {
			return err
		}

		*res, err = page.CaptureScreenshot().
			WithFormat(page.CaptureScreenshotFormatPng).
			WithQuality(100).
			WithFromSurface(true).
			Do(ctx)

		return err
	}
}

// extractURLs extracts all URLs from the HTML content
func extractURLs(html string, baseURL string) []string {
	base, _ := url.Parse(baseURL)

	hrefRegex := regexp.MustCompile(`href\s*=\s*["']([^"']+)["']`)
	srcRegex := regexp.MustCompile(`src\s*=\s*["']([^"']+)["']`)

	var urls []string
	urlSet := make(map[string]bool)

	matches := hrefRegex.FindAllStringSubmatch(html, -1)
	for _, match := range matches {
		if len(match) > 1 {
			extractedURL := strings.TrimSpace(match[1])
			resolvedURL := resolveURL(extractedURL, base)
			if resolvedURL != "" && !urlSet[resolvedURL] {
				urlSet[resolvedURL] = true
				urls = append(urls, resolvedURL)
			}
		}
	}

	matches = srcRegex.FindAllStringSubmatch(html, -1)
	for _, match := range matches {
		if len(match) > 1 {
			extractedURL := strings.TrimSpace(match[1])
			resolvedURL := resolveURL(extractedURL, base)
			if resolvedURL != "" && !urlSet[resolvedURL] {
				urlSet[resolvedURL] = true
				urls = append(urls, resolvedURL)
			}
		}
	}

	return urls
}

// resolveURL resolves relative URLs to absolute URLs
func resolveURL(rawURL string, base *url.URL) string {
	if rawURL == "" ||
		strings.HasPrefix(rawURL, "javascript:") ||
		strings.HasPrefix(rawURL, "mailto:") ||
		strings.HasPrefix(rawURL, "#") ||
		strings.HasPrefix(rawURL, "data:") {
		return ""
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	if parsed.IsAbs() {
		return rawURL
	}

	if base != nil {
		resolved := base.ResolveReference(parsed)
		return resolved.String()
	}

	return rawURL
}

// saveURLsToFile saves the extracted URLs to a file
func saveURLsToFile(filename string, urls []string) error {
	content := strings.Join(urls, "\n")
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("linkler kaydedilemedi: %w", err)
	}
	return nil
}
