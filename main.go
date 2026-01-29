package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	maxShowID  = 65000
	apiBaseURL = "https://api.tvmaze.com/shows"
)

type TVShow struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Language  string   `json:"language"`
	Genres    []string `json:"genres"`
	Status    string   `json:"status"`
	Runtime   int      `json:"runtime"`
	Premiered string   `json:"premiered"`
	Ended     string   `json:"ended"`
	Rating    Rating   `json:"rating"`
	Network   *Network `json:"network"`
	Image     *Image   `json:"image"`
	Summary   string   `json:"summary"`
	URL       string   `json:"url"`
}

type Rating struct {
	Average float64 `json:"average"`
}

type Network struct {
	Name    string   `json:"name"`
	Country *Country `json:"country"`
}

type Country struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type Image struct {
	Medium   string `json:"medium"`
	Original string `json:"original"`
}

type ShowEvent struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Language  string   `json:"language"`
	Genres    []string `json:"genres"`
	Status    string   `json:"status"`
	Runtime   int      `json:"runtime"`
	Premiered string   `json:"premiered"`
	Ended     string   `json:"ended"`
	Rating    float64  `json:"rating"`
	Network   string   `json:"network"`
	Country   string   `json:"country"`
	Image     string   `json:"image"`
	Summary   string   `json:"summary"`
	URL       string   `json:"url"`
	Timestamp string   `json:"timestamp"`
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func fetchRandomShow() (*TVShow, error) {
	for attempts := 0; attempts < 15; attempts++ {
		id := rand.Intn(maxShowID) + 1
		url := fmt.Sprintf("%s/%d", apiBaseURL, id)

		resp, err := httpClient.Get(url)
		if err != nil {
			continue
		}

		if resp.StatusCode == http.StatusNotFound {
			resp.Body.Close()
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			continue
		}

		var show TVShow
		if err := json.NewDecoder(resp.Body).Decode(&show); err != nil {
			resp.Body.Close()
			continue
		}
		resp.Body.Close()

		return &show, nil
	}

	return nil, fmt.Errorf("failed to fetch show after attempts")
}

func cleanSummary(summary string) string {
	summary = strings.ReplaceAll(summary, "<p>", "")
	summary = strings.ReplaceAll(summary, "</p>", "")
	summary = strings.ReplaceAll(summary, "<b>", "")
	summary = strings.ReplaceAll(summary, "</b>", "")
	summary = strings.ReplaceAll(summary, "<i>", "")
	summary = strings.ReplaceAll(summary, "</i>", "")
	summary = strings.ReplaceAll(summary, "<br>", " ")
	summary = strings.ReplaceAll(summary, "<br/>", " ")
	summary = strings.ReplaceAll(summary, "<br />", " ")

	if len(summary) > 300 {
		summary = summary[:300] + "..."
	}

	return summary
}

func transformShow(show *TVShow) ShowEvent {
	event := ShowEvent{
		ID:        show.ID,
		Name:      show.Name,
		Language:  show.Language,
		Genres:    show.Genres,
		Status:    show.Status,
		Runtime:   show.Runtime,
		Premiered: show.Premiered,
		Ended:     show.Ended,
		Rating:    show.Rating.Average,
		Summary:   cleanSummary(show.Summary),
		URL:       show.URL,
		Timestamp: time.Now().Format("15:04:05"),
	}

	if show.Image != nil && show.Image.Medium != "" {
		event.Image = show.Image.Medium
	}

	if show.Network != nil {
		event.Network = show.Network.Name
		if show.Network.Country != nil {
			event.Country = show.Network.Country.Name
		}
	}

	return event
}

func sseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	show, err := fetchRandomShow()
	if err == nil {
		event := transformShow(show)
		data, _ := json.Marshal(event)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			show, err := fetchRandomShow()
			if err != nil {
				log.Printf("Error fetching show: %v", err)
				continue
			}

			event := transformShow(show)
			data, err := json.Marshal(event)
			if err != nil {
				continue
			}

			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(indexHTML))
	tmpl.Execute(w, nil)
}

func main() {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", homeHandler)
	r.Get("/events", sseHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("📺 TV Show Stream running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>TV Show Stream</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <style>
        @keyframes fadeIn {
            from { opacity: 0; transform: translateY(-10px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .fade-in { animation: fadeIn 0.4s ease-out; }
        @keyframes pulse-border {
            0%, 100% { border-color: #8b5cf6; }
            50% { border-color: #06b6d4; }
        }
        .pulse-border { animation: pulse-border 2s infinite; }
    </style>
</head>
<body class="bg-gray-950 min-h-screen text-gray-100">
    <div class="container mx-auto px-4 py-8 max-w-5xl">
        <header class="text-center mb-8">
            <h1 class="text-4xl md:text-5xl font-bold bg-gradient-to-r from-violet-400 via-cyan-400 to-violet-400 bg-clip-text text-transparent mb-3">
                📺 TV Show Stream
            </h1>
            <p class="text-gray-400 text-lg">Real-time discovery from 60,000+ TV shows worldwide</p>
            <div class="mt-4 inline-flex items-center gap-2 px-4 py-2 bg-gray-900 rounded-full border border-gray-800">
                <span class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></span>
                <span class="text-sm text-gray-400">Live streaming from TV Maze API</span>
            </div>
        </header>

        <div class="mb-6 flex flex-wrap justify-center gap-3">
            <div class="px-4 py-2 bg-gray-900/50 rounded-xl border border-gray-800">
                <span class="text-gray-500 text-sm">Shows Discovered</span>
                <p class="text-xl font-bold text-violet-400" id="showCount">0</p>
            </div>
            <div class="px-4 py-2 bg-gray-900/50 rounded-xl border border-gray-800">
                <span class="text-gray-500 text-sm">Avg Rating</span>
                <p class="text-xl font-bold text-cyan-400" id="avgRating">-</p>
            </div>
            <div class="px-4 py-2 bg-gray-900/50 rounded-xl border border-gray-800">
                <span class="text-gray-500 text-sm">Countries</span>
                <p class="text-xl font-bold text-emerald-400" id="countryCount">0</p>
            </div>
        </div>

        <div id="shows" class="space-y-4"></div>

        <div id="empty" class="text-center py-16">
            <div class="w-16 h-16 border-4 border-violet-500/30 border-t-violet-500 rounded-full animate-spin mx-auto mb-4"></div>
            <p class="text-gray-500">Discovering TV shows...</p>
        </div>
    </div>

    <script>
        const showsContainer = document.getElementById('shows');
        const emptyState = document.getElementById('empty');
        const showCountEl = document.getElementById('showCount');
        const avgRatingEl = document.getElementById('avgRating');
        const countryCountEl = document.getElementById('countryCount');
        
        let showCount = 0;
        let totalRating = 0;
        let ratingCount = 0;
        const countries = new Set();
        const maxShows = 20;

        function getStatusColor(status) {
            const colors = {
                'Running': 'bg-green-500/20 text-green-400 border-green-500/30',
                'Ended': 'bg-red-500/20 text-red-400 border-red-500/30',
                'To Be Determined': 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
                'In Development': 'bg-blue-500/20 text-blue-400 border-blue-500/30'
            };
            return colors[status] || 'bg-gray-500/20 text-gray-400 border-gray-500/30';
        }

        function getRatingColor(rating) {
            if (rating >= 8) return 'text-green-400';
            if (rating >= 6) return 'text-yellow-400';
            if (rating >= 4) return 'text-orange-400';
            return 'text-red-400';
        }

        function createShowCard(show) {
            const genreBadges = (show.genres || []).slice(0, 3).map(g => 
                '<span class="px-2 py-1 bg-violet-500/20 text-violet-300 rounded-md text-xs border border-violet-500/30">' + g + '</span>'
            ).join('');

            const rating = show.rating ? show.rating.toFixed(1) : 'N/A';
            const ratingClass = show.rating ? getRatingColor(show.rating) : 'text-gray-500';

            return '<div class="fade-in bg-gray-900/50 rounded-2xl border border-gray-800 hover:border-violet-500/50 transition-all overflow-hidden">' +
                '<div class="flex flex-col md:flex-row">' +
                    (show.image ? 
                        '<div class="md:w-40 h-48 md:h-auto flex-shrink-0">' +
                            '<img src="' + show.image + '" alt="' + show.name + '" class="w-full h-full object-cover">' +
                        '</div>' 
                        : 
                        '<div class="md:w-40 h-48 md:h-auto flex-shrink-0 bg-gray-800 flex items-center justify-center">' +
                            '<span class="text-4xl">📺</span>' +
                        '</div>'
                    ) +
                    '<div class="flex-1 p-5">' +
                        '<div class="flex flex-wrap items-start justify-between gap-2 mb-3">' +
                            '<div>' +
                                '<h3 class="text-xl font-bold text-white">' + show.name + '</h3>' +
                                '<div class="flex flex-wrap items-center gap-2 mt-1 text-sm text-gray-400">' +
                                    (show.network ? '<span>📡 ' + show.network + '</span>' : '') +
                                    (show.country ? '<span>🌍 ' + show.country + '</span>' : '') +
                                    (show.premiered ? '<span>📅 ' + show.premiered + '</span>' : '') +
                                '</div>' +
                            '</div>' +
                            '<div class="flex items-center gap-2">' +
                                '<span class="px-3 py-1 border rounded-full text-xs font-medium ' + getStatusColor(show.status) + '">' + show.status + '</span>' +
                                '<span class="text-sm text-gray-500">' + show.timestamp + '</span>' +
                            '</div>' +
                        '</div>' +
                        '<div class="flex flex-wrap gap-2 mb-3">' + genreBadges + '</div>' +
                        '<p class="text-gray-400 text-sm mb-4 line-clamp-2">' + (show.summary || 'No description available.') + '</p>' +
                        '<div class="flex flex-wrap items-center justify-between gap-3">' +
                            '<div class="flex items-center gap-4">' +
                                '<div class="flex items-center gap-1">' +
                                    '<span class="text-yellow-500">⭐</span>' +
                                    '<span class="font-bold ' + ratingClass + '">' + rating + '</span>' +
                                '</div>' +
                                (show.runtime ? '<span class="text-gray-500 text-sm">⏱️ ' + show.runtime + ' min</span>' : '') +
                                (show.language ? '<span class="text-gray-500 text-sm">🗣️ ' + show.language + '</span>' : '') +
                            '</div>' +
                            '<a href="' + show.url + '" target="_blank" class="px-4 py-2 bg-violet-600 hover:bg-violet-500 text-white rounded-lg text-sm font-medium transition-colors">' +
                                'View on TVmaze →' +
                            '</a>' +
                        '</div>' +
                    '</div>' +
                '</div>' +
            '</div>';
        }

        function updateStats(show) {
            showCount++;
            showCountEl.textContent = showCount;

            if (show.rating) {
                totalRating += show.rating;
                ratingCount++;
                avgRatingEl.textContent = (totalRating / ratingCount).toFixed(1);
            }

            if (show.country) {
                countries.add(show.country);
                countryCountEl.textContent = countries.size;
            }
        }

        const eventSource = new EventSource('/events');

        eventSource.onmessage = function(e) {
            const show = JSON.parse(e.data);
            
            emptyState.classList.add('hidden');
            
            updateStats(show);
            
            showsContainer.insertAdjacentHTML('afterbegin', createShowCard(show));
            
            while (showsContainer.children.length > maxShows) {
                showsContainer.removeChild(showsContainer.lastChild);
            }
        };

        eventSource.onerror = function() {
            console.log('Connection lost, reconnecting...');
        };
    </script>
</body>
</html>`
