package auth

import (
	"linkedin-automation-demo/config"
	"linkedin-automation-demo/utils"
	"github.com/go-rod/rod"
)

func Login(page *rod.Page, cfg config.AppConfig) {
	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()

	page.MustElement(`#username`).MustInput(cfg.Email)
	utils.RandomDelay()

	page.MustElement(`#password`).MustInput(cfg.Password)
	utils.RandomDelay()

	page.MustElement(`button[type="submit"]`).MustClick()
	page.MustWaitLoad()
}
