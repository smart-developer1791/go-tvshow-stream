# 📺 TV Show Stream

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/SSE-Real--time-FF6B6B?style=for-the-badge&logo=lightning&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-CSS-06B6D4?style=for-the-badge&logo=tailwindcss&logoColor=white)
![TV Maze](https://img.shields.io/badge/TV_Maze-API-8B5CF6?style=for-the-badge&logo=tv&logoColor=white)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

Real-time TV show discovery stream using **Go**, **Server-Sent Events (SSE)**, and **TV Maze API**. Explore **60,000+ TV shows** from worldwide networks with live streaming updates!

## ✨ Features

- **🔴 Real-time Streaming** — New TV shows every 4 seconds via SSE
- **📊 Live Statistics** — Track shows discovered, average ratings, countries
- **🎭 Rich Show Data** — Genres, networks, ratings, runtime, and more
- **🖼️ Visual Cards** — Show posters with responsive design
- **🌍 Worldwide Coverage** — Shows from all networks and countries
- **📱 Responsive UI** — Beautiful Tailwind CSS interface

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-tvshow-stream
cd go-tvshow-stream
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open http://localhost:8080 in your browser.

## 🏗️ Project Structure

```text
go-tvshow-stream/
├── main.go          # Server, SSE handler, API integration
├── go.mod           # Go module definition
├── render.yaml      # Render deployment config
├── .gitignore       # Git ignore rules
└── README.md        # Documentation
```

## 🔧 Dependencies

| Package | Purpose |
|---------|---------|
| [chi](https://github.com/go-chi/chi) | Lightweight HTTP router |

## 📡 API Reference

This project uses the [TV Maze API](https://www.tvmaze.com/api):

- **Endpoint**: `https://api.tvmaze.com/shows/:id`
- **Rate Limit**: 20 calls per 10 seconds
- **Auth**: None required (public API)

## 🎯 SSE Endpoint

```text
GET /events
Content-Type: text/event-stream
```

**Event Data:**

```json
{
  "id": 82,
  "name": "Game of Thrones",
  "language": "English",
  "genres": ["Drama", "Adventure", "Fantasy"],
  "status": "Ended",
  "runtime": 60,
  "premiered": "2011-04-17",
  "rating": 9.0,
  "network": "HBO",
  "country": "United States",
  "image": "https://static.tvmaze.com/uploads/images/...",
  "summary": "Based on the bestselling book series...",
  "url": "https://www.tvmaze.com/shows/82/game-of-thrones",
  "timestamp": "14:32:15"
}
```

## 🌐 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |

## 📊 Show Status Types

| Status | Color | Description |
|--------|-------|-------------|
| Running | 🟢 Green | Currently airing |
| Ended | 🔴 Red | Series concluded |
| To Be Determined | 🟡 Yellow | Awaiting renewal |
| In Development | 🔵 Blue | Not yet aired |

## 🎨 Tech Stack

- **Backend**: Go 1.23+
- **Router**: Chi v5
- **Frontend**: Tailwind CSS (CDN)
- **Streaming**: Server-Sent Events
- **API**: TV Maze (REST)

## 📈 Live Stats Tracked

- **Shows Discovered** — Total unique shows streamed
- **Average Rating** — Mean rating of all shows
- **Countries** — Unique countries represented

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
