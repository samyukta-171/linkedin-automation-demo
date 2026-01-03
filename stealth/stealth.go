package stealth

import "github.com/go-rod/rod"

func ApplyStealth(page *rod.Page) {
	page.MustEval(`() => {
		Object.defineProperty(navigator, 'webdriver', { get: () => undefined });
	}`)
}
