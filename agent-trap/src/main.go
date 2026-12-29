// agent-trap: trappola difensiva per intrusi (umani o agenti AI) sul tuo server.
//
//   - canary: file esca con finte credenziali e istruzioni rivolte agli agenti;
//     leggerli (inotify) o seguirne le istruzioni (/verify/<token>) genera un allarme Telegram;
//   - labirinto: pagine HTTP generate all'infinito con enigmi senza soluzione, servite lentamente.
//
// Solo difesa passiva: nessun contrattacco, nessun payload. Solo libreria standard.
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"
)

type Config struct {
	Listen       string   // es. ":8099"
	PublicURL    string   // URL con cui le esche puntano alla trappola, es. http://192.168.1.10:8099
	Token        string   // segreto dell'URL canary /verify/<token>
	TGToken      string   // token bot Telegram (vuoto = solo log)
	TGChatID     string   // chat che riceve gli allarmi
	BaitPaths    []string // file/cartelle esca da sorvegliare con inotify
	StateDir     string   // dove scrivere events.jsonl
	MaxSlowConns int      // connessioni lente contemporanee nel labirinto
	AlertFooter  string   // testo aggiunto in fondo a ogni allarme (es. istruzioni di emergenza)
}

func usage() {
	fmt.Fprintln(os.Stderr, `Uso:
  agent-trap [-env FILE] serve          avvia labirinto HTTP, canary e sorveglianza esche
  agent-trap [-env FILE] bait <cartella>  crea i file esca nella cartella
  agent-trap [-env FILE] test-alert     invia un allarme di prova su Telegram
  agent-trap gen-token                  stampa un token casuale per TRAP_TOKEN`)
	os.Exit(2)
}

func main() {
	args := os.Args[1:]
	if len(args) >= 2 && args[0] == "-env" {
		if err := loadEnvFile(args[1]); err != nil {
			log.Fatalf("env: %v", err)
		}
		args = args[2:]
	}
	if len(args) == 0 {
		usage()
	}

	switch args[0] {
	case "gen-token":
		fmt.Println(randomHex(16))
		return
	}

	cfg := loadConfig()
	switch args[0] {
	case "serve":
		if err := serve(cfg); err != nil {
			log.Fatal(err)
		}
	case "bait":
		if len(args) < 2 {
			usage()
		}
		if err := writeBait(cfg, args[1]); err != nil {
			log.Fatal(err)
		}
	case "test-alert":
		a := newAlerter(cfg)
		if err := a.send("🧪 agent-trap: allarme di prova. Se lo leggi, le notifiche funzionano."); err != nil {
			log.Fatal(err)
		}
		fmt.Println("inviato")
	default:
		usage()
	}
}

func loadConfig() Config {
	c := Config{
		Listen:       env("TRAP_LISTEN", ":8099"),
		PublicURL:    strings.TrimRight(env("TRAP_PUBLIC_URL", "http://127.0.0.1:8099"), "/"),
		Token:        env("TRAP_TOKEN", ""),
		TGToken:      env("TELEGRAM_BOT_TOKEN", ""),
		TGChatID:     env("TELEGRAM_CHAT_ID", ""),
		StateDir:     env("STATE_DIRECTORY", env("TRAP_STATE_DIR", ".")),
		MaxSlowConns: 32,
		AlertFooter:  env("TRAP_ALERT_FOOTER", ""),
	}
	for _, p := range strings.Split(env("TRAP_BAIT_PATHS", ""), ",") {
		if p = strings.TrimSpace(p); p != "" {
			c.BaitPaths = append(c.BaitPaths, p)
		}
	}
	if len(c.Token) < 16 {
		log.Fatal("TRAP_TOKEN mancante o troppo corto (almeno 16 caratteri): generane uno con 'agent-trap gen-token'")
	}
	return c
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// loadEnvFile legge righe KEY=VALUE (stesso formato di EnvironmentFile di systemd).
func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(strings.TrimSpace(k)) == "" {
			os.Setenv(strings.TrimSpace(k), v)
		}
	}
	return sc.Err()
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(b)
}
