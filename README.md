# LinkedIn Browser Automation (Educational Proof-of-Concept)

## Overview
This project is an educational proof-of-concept demonstrating browser automation using the Go programming language and the Rod library.

The application launches a real browser instance, navigates to LinkedIn’s public homepage, and demonstrates how modern platforms respond to automated sessions.

## Disclaimer
This project is strictly for educational and evaluation purposes.
It is not intended for production use.
No attempts are made to bypass security mechanisms or automate real user accounts.

## Tech Stack
- Go (Golang)
- Rod (Browser Automation Library)
- Chromium (via Rod)

## What This Project Demonstrates
- Real browser automation using Go
- Navigation to a real-world website (LinkedIn)
- Awareness of platform security mechanisms
- Ethical stopping point at security verification (CAPTCHA)

## What This Project Does NOT Do
- Does not log in to LinkedIn
- Does not create new LinkedIn accounts
- Does not bypass CAPTCHA or security checks
- Does not automate user actions

## How to Run
1. Install Go
2. Clone the repository
3. Run the following command:
   go run ./cmd

## Notes
When accessing LinkedIn through automated browser sessions, a security verification (CAPTCHA) may appear.
This is expected behavior.
The automation intentionally stops at this point to respect platform policies.
