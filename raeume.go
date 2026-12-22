package main

import (
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/Dschonas04/baukasten/sso"
	"github.com/Dschonas04/baukasten/web"
	"github.com/jackc/pgx/v5"
)

type Raum struct {
	ID, Kennung, Name, Gastgeber, GastgeberName string
	Gaeste                                      bool
	Erstellt                                    time.Time
	Zuletzt                                     *time.Time
	Jetzt                                       int
	Kennwort                                    string // Hash, leer: keins
	Beginn                                      *time.Time
}

func (a *App) raumLaden(r *http.Request, kennung string) (Raum, error) {
	var x Raum
	err := a.db.QueryRow(r.Context(), `SELECT id::text, kennung, name, gastgeber, gastgeber_name, gaeste, erstellt, zuletzt, kennwort, beginn
		FROM raeume WHERE kennung=$1`, kennung).
		Scan(&x.ID, &x.Kennung, &x.Name, &x.Gastgeber, &x.GastgeberName, &x.Gaeste, &x.Erstellt, &x.Zuletzt, &x.Kennwort, &x.Beginn)
	return x, err
}

func (a *App) start(w http.ResponseWriter, r *http.Request) {
	kennung, _, _ := a.wer(r)
	rows, _ := a.db.Query(r.Context(), `SELECT id::text, kennung, name, gastgeber, gastgeber_name, gaeste, erstellt, zuletzt, kennwort, beginn
		FROM raeume WHERE gastgeber=$1 ORDER BY (beginn IS NULL OR beginn < now() - interval '2 hours'), beginn, COALESCE(zuletzt, erstellt) DESC`, kennung)
	l, err := pgx.CollectRows(rows, func(z pgx.CollectableRow) (x Raum, err error) {
		err = z.Scan(&x.ID, &x.Kennung, &x.Name, &x.Gastgeber, &x.GastgeberName, &x.Gaeste, &x.Erstellt, &x.Zuletzt, &x.Kennwort, &x.Beginn)
		x.Jetzt = a.hub.anzahl(x.Kennung)
		return x, err
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	a.v.zeigen(w, r, "start", a.daten(r, "Räume", "start", map[string]any{"Raeume": l, "Basis": basis(r)}))
}

func basis(r *http.Request) string {
	schema := "http"
	if sso.Sicher(r) {
		schema = "https"
	}
	return schema + "://" + r.Host
}

func (a *App) raumAnlegen(w http.ResponseWriter, r *http.Request) {
	if !web.PruefeFormular(w, r) {
		return
	}
	kennung, name, ok := a.wer(r)
	if !ok {
		http.Error(w, "Bitte anmelden", http.StatusUnauthorized)
		return
	}
	titel := sauber(r.FormValue("name"), 100)
	if titel == "" {
		titel = "Besprechung"
	}
	beginn, ok := beginnLesen(r.FormValue("beginn"))
	if !ok {
		web.Zurueck(w, r, "/", "Den Termin gibt es so nicht")
		return
	}
	geheim := ""
	if p := r.FormValue("kennwort"); len(p) > 200 {
		web.Zurueck(w, r, "/", "Das Kennwort ist zu lang")
		return
	} else if p != "" {
		geheim = sso.PasswortHash(p)
	}
	k := neueKennung()
	if _, err := a.db.Exec(r.Context(), `INSERT INTO raeume (kennung, name, gastgeber, gastgeber_name, gaeste, kennwort, beginn) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		k, titel, kennung, name, r.FormValue("gaeste") == "ja", geheim, beginn); err != nil {
		log.Printf("Raum anlegen: %v", err)
		web.Zurueck(w, r, "/", "Nicht angelegt")
		return
	}
	if beginn != nil {
		web.Zurueck(w, r, "/", "Termin angelegt")
		return
	}
	http.Redirect(w, r, "/r/"+k, http.StatusSeeOther)
}

func (a *App) raumLoeschen(w http.ResponseWriter, r *http.Request) {
	if !web.PruefeFormular(w, r) {
		return
	}
	kennung, _, _ := a.wer(r)
	var k string
	if a.db.QueryRow(r.Context(), `DELETE FROM raeume WHERE id::text=$1 AND gastgeber=$2 RETURNING kennung`, r.PathValue("id"), kennung).Scan(&k) == nil {
		a.hub.schliessen(k)
	}
	web.Zurueck(w, r, "/", "Raum gelöscht")
}

// raum: die Konferenz selbst. Ohne Anmeldung nur, wenn der Raum Gäste
// zulässt; sonst geht es zur Anmeldung und zurück.
func (a *App) raum(w http.ResponseWriter, r *http.Request) {
	x, err := a.raumLaden(r, r.PathValue("kennung"))
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		a.v.zeigen(w, r, "fehlt", a.daten(r, "Kein Raum", "", nil))
		return
	}
	kennung, name, angemeldet := a.wer(r)
	if !angemeldet && !x.Gaeste {
		http.Redirect(w, r, "/sso/seite?ziel="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	a.v.zeigen(w, r, "raum", a.daten(r, x.Name, "", map[string]any{
		"R": x, "Angemeldet": angemeldet, "Name": name, "Gastgeber": kennung == x.Gastgeber,
		"Reaktionen": reaktionen, "Link": basis(r) + "/r/" + x.Kennung,
	}))
}
