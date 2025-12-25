## LinkedIn Automation 

### Project Overview:

This repository contains a Go-based LinkedIn automation proof of concept that demonstrates advanced browser automation capabilities, human-like interaction simulation, and stealth anti-detection mechanisms. The objective of this project is to showcase technical competency in designing automation workflows, managing browser behavior, and implementing intelligent strategies to reduce bot-detection risks.

### Tech Stack:

Programming Language: Go

Browser Automation: Rod

Configuration Management: Environment variables and configuration files

Persistence: SQLite or JSON-based storage

Logging: Structured logging with contextual details

### Folder Structure:

Folder Structure
```
linkedin-automation
│── cmd/                # main entry
│── auth/               # authentication & session management
│── search/             # search & profile scraping
│── messaging/          # message handling & automation
│── connect/            # connection request automation
│── stealth/            # anti-bot + human behavior logic
│── storage/            # sqlite / json persistence
│── config/             # config management
│── logs/               # structured logs
│── .env.example        # environment template
│── go.mod
│── go.sum
│── README.md
```

### Setup Steps

1️. **Clone the repository**
```bash
git clone https://github.com/username/linkedin-automation.git
cd linkedin-automation
```

2️. **Copy the environment template**
```bash
cp .env.example .env
```
> Fill in your credentials and configuration in `.env`

3️. **Install dependencies**
```bash
go mod tidy
```

4️. **Run the project**
```bash
go run cmd/main.go
```
### Stealth Techniques Used
This project implements **mandatory stealth mechanisms** + multiple advanced techniques to mimic real human usage and reduce bot detection risk.

**Mandatory Techniques**
- Human-like mouse movement with trajectory curves  
- Randomized action delays  
- Browser fingerprint masking (UA spoofing, navigator flags, viewport tuning)

**Additional Techniques**
- Random scrolling with acceleration / deceleration  
- Realistic typing simulation with correction behavior  
- Cursor hovering & wandering patterns  
- Action rate limiting & scheduling windows  
- Daily throttle limits & cooldown rules

These simulate authentic user presence, behavior unpredictability, and natural browsing rhythm.

### Disclaimer:
This project is built **ONLY** for:
- Educational Learning  
- Technical Evaluation  
- Demonstrating Browser Automation Concepts  

### Demonstartion link:
https://www.loom.com/share/1e15ba78905940ef9ba5c23c6018efa8


