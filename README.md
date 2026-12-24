<p align="center"><img src="docs/logo.svg" width="76" alt=""></p>
<h1 align="center">Meetr</h1>
<p align="center">Videokonferenzen im Browser, auf dem eigenen Server.</p>

<p align="center">

[![prüfen](https://github.com/Dschonas04/meetr/actions/workflows/pruefen.yml/badge.svg)](https://github.com/Dschonas04/meetr/actions/workflows/pruefen.yml)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8)](https://go.dev)
[![PostgreSQL 17](https://img.shields.io/badge/PostgreSQL-17-4169E1)](https://www.postgresql.org)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-blue.svg)](LICENSE)

</p>

![Raum](docs/raum.png)

## Was es kann

| Bereich | Funktionen |
|---|---|
| Räume | per Link, mit Kennwort, mit Termin und Kalenderdatei |
| Gäste | ohne Konto, warten bis zum Einlass |
| Gespräch | Video, Ton, Bildschirm teilen (auch ohne Kamera), Chat, Hand heben, Reaktionen |
| Ansicht | Galerie oder Sprecheransicht, auch am Handy |
| Moderation | stummschalten, Kamera aus, entfernen, Raum abschließen |

## Starten

```bash
cp .env.beispiel .env            # Kennwort für die Datenbank eintragen
docker compose up -d --build
docker compose logs meetr        # Link mit Einrichtungscode
```

Meetr läuft unter `http://<host>:8370`. **Kamera und Mikrofon geben Browser nur
über HTTPS frei** (oder auf localhost), also gehört TLS davor. Das erste Konto
aus dem Link verwaltet die App, bei OIDC trägt man den Admin in `MEETR_ADMIN` ein.

## Wie die Verbindung läuft

Video und Ton gehen per WebRTC direkt zwischen den Teilnehmenden, der Server
vermittelt nur. Er braucht dafür keine UDP-Ports.

* Im selben Netz reicht das ohne weiteres.
* Von außerhalb braucht es einen TURN-Server, einzutragen in `MEETR_ICE`. Dessen
  Zugangsdaten bekommt nur, wer im Raum zugelassen ist.

## Grenzen

* Hinter einem Proxy auf demselben Rechner den Port nur an `127.0.0.1` binden, sonst
  ist die Adresse eines Gastes fälschbar (die Grenze je Raum gilt trotzdem).
* Kein SFU: jeder schickt an jeden, deshalb höchstens 12 Personen, flüssig eher 4 bis 6.
* Keine Aufzeichnung, keine Untertitel, kein Ton beim Bildschirmteilen.
* Rät jemand aus vielen Netzen am Kennwort, warten unbekannte Gäste mit. Gastgeber,
  Konten und wer schon einmal drin war, kommen weiter hinein.
* Ein abgeschlossener Raum öffnet sich, wenn alle gegangen sind.

## Entwickeln

```bash
go test ./...
# mit Datenbank; der Name muss mit pruef beginnen
MEETR_TEST_DB=postgres://.../pruef_meetr go test -p 1 ./...
```

Go 1.27, PostgreSQL 17.

## Fertiges Image

`ghcr.io/dschonas04/meetr` gibt es für amd64 und arm64, Tags `latest`, `0.1` und die
volle Version. In `docker-compose.yml` steht dann `image: ghcr.io/dschonas04/meetr:0.1`
statt `build: .`.

## Lizenz

MIT, siehe [LICENSE](LICENSE).
