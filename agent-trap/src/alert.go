package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	alertCooldown = 10 * time.Minute // stessa sorgente: al massimo un allarme ogni 10 minuti
	maxLogBytes   = 10 << 20         // events.jsonl ruota a 10 MB
)

type Event struct {
	Time   time.Time `json:"time"`
	Kind   string    `json:"kind"` // canary | maze | bait_read
	Source string    `json:"source"`
	Detail string    `json:"detail"`
	UA     string    `json:"ua,omitempty"`
}

type Alerter struct {
	cfg     Config
	client  *http.Client
	mu      sync.Mutex
	last    map[string]time.Time // chiave (kind|source) -> ultimo allarme inviato
	skipped map[string]int       // eventi non notificati durante il cooldown
}

func newAlerter(cfg Config) *Alerter {
	return &Alerter{
		cfg:     cfg,
		client:  &http.Client{Timeout: 10 * time.Second},
		last:    map[string]time.Time{},
		skipped: map[string]int{},
	}
}

// record scrive sempre l'evento nel log e manda un allarme Telegram rispettando il cooldown.
func (a *Alerter) record(ev Event, headline string) {
	ev.Time = time.Now()
	a.appendLog(ev)

	key := ev.Kind + "|" + ev.Source
	a.mu.Lock()
	if t, ok := a.last[key]; ok && time.Since(t) < alertCooldown {
		a.skipped[key]++
		a.mu.Unlock()
		return
	}
	extra := a.skipped[key]
	a.last[key] = time.Now()
	a.skipped[key] = 0
	a.mu.Unlock()

	msg := fmt.Sprintf("%s\nTipo: %s\nSorgente: %s\nDettaglio: %s", headline, ev.Kind, ev.Source, ev.Detail)
	if ev.UA != "" {
		msg += "\nUser-Agent: " + truncate(ev.UA, 200)
	}
	if extra > 0 {
		msg += fmt.Sprintf("\n(+%d eventi simili negli ultimi %d minuti)", extra, int(alertCooldown.Minutes()))
	}
	if a.cfg.AlertFooter != "" {
		msg += "\n\n" + a.cfg.AlertFooter
	}
	go func() {
		if err := a.send(msg); err != nil {
			log.Printf("telegram: %v", err)
		}
	}()
}

func (a *Alerter) send(text string) error {
	if a.cfg.TGToken == "" || a.cfg.TGChatID == "" {
		log.Printf("ALLARME (Telegram non configurato): %s", text)
		return nil
	}
	endpoint := "https://api.telegram.org/bot" + a.cfg.TGToken + "/sendMessage"
	resp, err := a.client.PostForm(endpoint, url.Values{
		"chat_id":                  {a.cfg.TGChatID},
		"text":                     {text},
		"disable_web_page_preview": {"true"},
	})
	if err != nil {
		return fmt.Errorf("invio fallito") // non riportare l'URL: contiene il token del bot
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("risposta HTTP %d", resp.StatusCode)
	}
	return nil
}

func (a *Alerter) appendLog(ev Event) {
	a.mu.Lock()
	defer a.mu.Unlock()
	path := filepath.Join(a.cfg.StateDir, "events.jsonl")
	if st, err := os.Stat(path); err == nil && st.Size() > maxLogBytes {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Printf("log eventi: %v", err)
		return
	}
	defer f.Close()
	b, _ := json.Marshal(ev)
	f.Write(append(b, '\n'))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
