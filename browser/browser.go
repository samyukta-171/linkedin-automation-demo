package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func StartBrowser(headless bool) (*rod.Browser, error) {
	// Launch browser with proper configuration for desktop viewport
	l := launcher.New().
		Headless(headless).
		Devtools(false).
		Set("--start-maximized").
		Set("--window-size", "1920,1080").
		Set("--disable-blink-features", "AutomationControlled").
		Set("--force-device-scale-factor", "1").
		Set("--high-dpi-support", "1").
		Set("--user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	
	url, err := l.Launch()
	if err != nil {
		return nil, err
	}

	browser := rod.New().ControlURL(url)
	err = browser.Connect()
	if err != nil {
		return nil, err
	}

	return browser, nil
}
