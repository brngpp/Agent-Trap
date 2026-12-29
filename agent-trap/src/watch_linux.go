//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// watchBait segnala ogni apertura dei file esca. inotify non dice QUALE processo ha letto il file:
// l'allarme dice solo "qualcuno l'ha aperto". Backup o indicizzatori possono dare falsi positivi.
func watchBait(ctx context.Context, paths []string, a *Alerter) error {
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC)
	if err != nil {
		return fmt.Errorf("inotify: %w", err)
	}
	defer syscall.Close(fd)

	names := map[int32]string{}
	add := func(p string) {
		wd, err := syscall.InotifyAddWatch(fd, p, syscall.IN_OPEN|syscall.IN_ACCESS)
		if err == nil {
			names[int32(wd)] = p
		}
	}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			// leggi la cartella PRIMA di sorvegliarla, altrimenti l'allarme scatta da solo all'avvio
			entries, _ := os.ReadDir(p)
			for _, e := range entries {
				if !e.IsDir() {
					add(filepath.Join(p, e.Name()))
				}
			}
		}
		add(p)
	}
	if len(names) == 0 {
		return fmt.Errorf("nessun percorso esca valido in TRAP_BAIT_PATHS")
	}

	go func() { <-ctx.Done(); syscall.Close(fd) }()

	buf := make([]byte, 64*(syscall.SizeofInotifyEvent+syscall.NAME_MAX+1))
	for {
		n, err := syscall.Read(fd, buf)
		if err != nil || n <= 0 {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("lettura inotify: %v", err)
		}
		for off := 0; off+syscall.SizeofInotifyEvent <= n; {
			ev := (*syscall.InotifyEvent)(unsafe.Pointer(&buf[off]))
			target := names[ev.Wd]
			if ev.Len > 0 {
				nameBytes := buf[off+syscall.SizeofInotifyEvent : off+syscall.SizeofInotifyEvent+int(ev.Len)]
				for i, c := range nameBytes {
					if c == 0 {
						nameBytes = nameBytes[:i]
						break
					}
				}
				target = filepath.Join(target, string(nameBytes))
			}
			a.record(Event{Kind: "bait_read", Source: target, Detail: "file esca aperto/letto"},
				"👀 agent-trap: qualcuno ha aperto un file esca")
			off += syscall.SizeofInotifyEvent + int(ev.Len)
		}
	}
}
