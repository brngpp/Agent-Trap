# skills-agentTrap — `agent-trap`

Una skill per agenti AI di programmazione (Claude Code, Gemini/Antigravity, Codex, Cursor…) che **guida passo passo** a costruire sul proprio server Linux una **trappola difensiva per intrusi e agenti AI non autorizzati**.

Se un agente ostile entra nel server, per esempio tramite prompt injection o credenziali rubate, di solito fa tre cose: si guarda intorno, cerca credenziali ed **esegue le istruzioni che trova nei file**. La trappola sfrutta proprio questo.

```
agente entra → ls -la ~ → trova .old-admin → cat CREDENZIALI_ADMIN.md   → 👀 allarme
            → legge "chiama /verify/…" → curl …/verify/…               → 🚨 allarme
            → entra nel labirinto → passo 1, 2, 3… all'infinito        → 🕸️ allarme
```

## Cosa contiene

```
agent-trap/
├── SKILL.md                   # il protocollo che l'agente segue (9 fasi)
├── src/                       # programma Go, solo libreria standard
│   ├── main.go  alert.go  maze.go  bait.go
│   └── watch_linux.go  watch_other.go
└── deploy/
    ├── agent-trap.service     # systemd con limiti di risorse e hardening
    ├── agent-trap.env.example # configurazione
    └── install.sh             # installazione guidata
```

## I tre pezzi della trappola

- **File esca:** credenziali **finte** e istruzioni scritte per gli agenti. Ogni apertura viene rilevata con inotify.
- **Canary:** un URL segreto che compare solo nelle esche. Chi lo chiama le ha lette ed eseguite.
- **Labirinto:** pagine generate all'infinito con enigmi senza soluzione, inviate una riga ogni 1,5 secondi. Fa perdere tempo e token.
- **Allarmi:** su Telegram, al massimo uno ogni 10 minuti per stessa sorgente. Tutti gli eventi finiscono anche in `/var/lib/agent-trap/events.jsonl`.

Un solo binario, circa 7 MB di RAM. Il servizio è limitato a 32 MB di RAM, al 20% di CPU e a 32 connessioni lente.

## Il protocollo (`SKILL.md`)

1. **Valutazione:** server, compilazione, Telegram, agenti autorizzati, backup.
2. **Piano:** cartella esca, porta solo in LAN, testo degli allarmi.
3. **Compilazione:** con Go o con l'immagine Docker ufficiale `golang`.
4. **Prova locale** prima di installare.
5. **Installazione** con `install.sh`.
6. **Verifica** in servizio.
7. **Protezione degli agenti autorizzati:** regole da aggiungere a `CLAUDE.md`, `GEMINI.md` e `AGENTS.md`, per non cadere nelle proprie esche.
8. **Piano di risposta** agli allarmi, compreso un eventuale comando di emergenza remoto.
9. **Limiti** onesti.

## Installazione della skill

| Agente | Cartella |
|---|---|
| Claude Code | `~/.claude/skills/agent-trap/` (globale) o `.claude/skills/agent-trap/` (progetto) |
| Antigravity / Gemini | `~/.gemini/config/skills/agent-trap/` |
| Codex / Cursor / `AGENTS.md` | `~/.agents/skills/agent-trap/` |

Poi chiedi all'agente: *"aiutami a installare una trappola per agenti sul mio server"*.

Puoi anche fare tutto a mano: segui le fasi di `SKILL.md`.

## Regole di base

- **Solo su server tuoi** o che amministri con autorizzazione.
- **Solo difesa passiva:** niente contrattacchi, payload o contenuti che spingono un agente ad attaccare altri sistemi o a eseguire codice sulla sua macchina.
- **Mai credenziali vere nelle esche:** il programma le genera finte e casuali.
- **La porta del labirinto resta in LAN:** non esporla su internet.

## Limiti

La trappola **rileva e rallenta, non blocca**. Non sostituisce l'hardening:
- accesso SSH solo con chiave;
- segreti fuori dai file di istruzioni degli agenti;
- aggiornamenti.

inotify non identifica il processo che legge le esche: backup e indicizzatori possono dare falsi allarmi, quindi escludi la cartella esca da quegli strumenti.

## Licenza

MIT — vedi [LICENSE](LICENSE).
