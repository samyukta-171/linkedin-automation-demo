package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"linkedin-automation-demo/browser"
	"github.com/go-rod/rod/lib/proto"
)

func main() {
	fmt.Println("Starting browser...")

	br, err := browser.StartBrowser(false)
	if err != nil {
		log.Fatalf("Failed to start browser: %v", err)
	}
	defer br.Close()

	fmt.Println("Opening LinkedIn...")
	page := br.MustPage()
	
	// Set desktop viewport size to 1920x1080 with proper scaling
	screenWidth := 1920
	screenHeight := 1080
	err = page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:             1920,
		Height:            1080,
		DeviceScaleFactor: 1.0,
		Mobile:            false,
		ScreenWidth:       &screenWidth,
		ScreenHeight:      &screenHeight,
	})
	if err != nil {
		log.Printf("Warning: Failed to set viewport: %v", err)
	}
	
	// Set zoom level to 100% (1.0)
	_, err = page.Eval(`() => { document.body.style.zoom = '100%'; }`)
	if err != nil {
		log.Printf("Warning: Failed to set zoom level: %v", err)
	}
	
	// Maximize window to fullscreen
	err = page.SetWindow(&proto.BrowserBounds{
		WindowState: proto.BrowserWindowStateMaximized,
	})
	if err != nil {
		log.Printf("Warning: Failed to maximize window: %v", err)
	}
	
	err = page.Navigate("https://www.linkedin.com")
	if err != nil {
		log.Fatalf("Failed to navigate to LinkedIn: %v", err)
	}

	err = page.WaitLoad()
	if err != nil {
		log.Fatalf("Failed to wait for page load: %v", err)
	}

	fmt.Println("LinkedIn loaded successfully!")
	fmt.Println("Browser will stay open. Press Enter to close...")
	
	// Wait for user input before closing
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')

	fmt.Println("Closing browser...")
}
