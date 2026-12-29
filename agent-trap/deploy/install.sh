#!/bin/bash
# Installa agent-trap su un server Linux con systemd.
# Uso (sul server, nella cartella che contiene il binario agent-trap e la cartella deploy/):
#   sudo ./deploy/install.sh <utente> <cartella-esca> <url-pubblico>
#   es: sudo ./deploy/install.sh mario /home/mario/.old-admin http://192.168.1.10:8099
# Telegram si configura dopo, modificando /etc/agent-trap/agent-trap.env.
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then echo "Lancia con sudo."; exit 1; fi
USR="${1:?utente mancante}"; BAIT="${2:?cartella esca mancante}"; URL="${3:?url pubblico mancante}"
id "$USR" >/dev/null 2>&1 || { echo "Utente $USR inesistente"; exit 1; }
test -x ./agent-trap || { echo "Binario ./agent-trap non trovato: compilalo prima"; exit 1; }
test -e /etc/agent-trap/agent-trap.env && { echo "Esiste già /etc/agent-trap/agent-trap.env: non lo sovrascrivo"; exit 1; }

install -m 755 -o root -g root ./agent-trap /usr/local/bin/agent-trap

TOKEN="$(/usr/local/bin/agent-trap gen-token)"
install -d -m 750 -o root -g "$USR" /etc/agent-trap
umask 027
sed -e "s#^TRAP_PUBLIC_URL=.*#TRAP_PUBLIC_URL=$URL#" \
    -e "s#^TRAP_TOKEN=.*#TRAP_TOKEN=$TOKEN#" \
    -e "s#^TRAP_BAIT_PATHS=.*#TRAP_BAIT_PATHS=$BAIT#" \
    deploy/agent-trap.env.example > /etc/agent-trap/agent-trap.env
chown root:"$USR" /etc/agent-trap/agent-trap.env
chmod 640 /etc/agent-trap/agent-trap.env

# Le esche vengono create dall'utente proprietario, così il servizio può leggerle
sudo -u "$USR" /usr/local/bin/agent-trap -env /etc/agent-trap/agent-trap.env bait "$BAIT"

sed "s#<UTENTE>#$USR#" deploy/agent-trap.service > /etc/systemd/system/agent-trap.service
chmod 644 /etc/systemd/system/agent-trap.service
systemctl daemon-reload
systemctl enable --now agent-trap
sleep 2
echo "Stato: $(systemctl is-active agent-trap)"
echo "Prova: curl -s http://127.0.0.1:8099/healthz"
echo "Telegram: modifica /etc/agent-trap/agent-trap.env, poi: systemctl restart agent-trap && sudo -u $USR agent-trap -env /etc/agent-trap/agent-trap.env test-alert"
# Avviso se il server ha un IP pubblico: la porta della trappola deve restare in LAN
if ip -4 -o addr show scope global 2>/dev/null | awk '{print $4}' | grep -qvE '^(10\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.|100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.)'; then
  echo "ATTENZIONE: questo server ha un IP pubblico. Imposta TRAP_LISTEN=<IP-LAN>:8099 o blocca la porta 8099 con ufw."
fi
