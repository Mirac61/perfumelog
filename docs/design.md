# Design

## Idee

Farbig, ruhig, genau, wie Flakons aus farbigem Glas in einem Regal. **Farbe kommt nur von zwei Dingen: den Flakonfotos und den Duftrichtungen.** Deshalb gibt es keine Akzentfarbe. Hauptknöpfe sind in Textfarbe gefüllt. Die Duftfarben **tragen** das Design: als Flächen und Bänder, nicht nur als kleine Punkte.

> **Stand v2 (26.11.2026):** Der Nutzer fand den ersten Entwurf langweilig und „typisch AI“: Farben kaum sichtbar, zu viele Kästen, kein Laptop-Layout. Abgenommen ist die Skizze [design-skizze-v2.html](design-skizze-v2.html). Umsetzung: [Plan](superpowers/plans/2026-11-26-design-v2.md).

Das eine Wiedererkennungsmerkmal ist der **Duftverlauf**: Kopf, Herz und Basis untereinander in der Reihenfolge, in der man sie riecht. Ein senkrechter Balken links wird von Schicht zu Schicht kräftiger. Keine gezeichnete Dreiecks-Pyramide, auf 375 px wäre darin kein Platz für Text. Der Duftverlauf bekommt keine Zeitangaben. Zeiten gibt es nur beim Zeitstrahl der Haltbarkeit, und nur die dokumentierten (siehe unten).

## Farben

Die Werte gehören in die CSS-Variablen, die `shadcn-templ init` anlegt (`--background`, `--foreground`, `--card`, `--primary`, …). Kein zweites Token-System daneben.

| Rolle | Hell | Dunkel |
|---|---|---|
| Hintergrund | `#F6F7F9` | `#16171E` |
| Fläche | `#FFFFFF` | `#20222C` |
| Text, auch Hauptknopf | `#1C1F2A` | `#ECEDF3` |
| Nebentext | `#555B6E` | `#A9AEBF` |
| Rahmen von Eingaben, Fokusring | `#858B9E` | `#6E7488` |
| Trennlinien, leere Balkenfelder | `#D5D9E2` | `#363948` |
| Gefahr | `#A8233B` | `#F08A9B` |

Berechnet: Text, Nebentext und Gefahr erreichen mindestens 4,5:1, die Rahmenfarbe mindestens 3:1, jeweils auf Hintergrund und Fläche. Text auf dem Hauptknopf nutzt die Flächenfarbe. Der Fokusring ist mindestens 2 px stark und hat 2 px Abstand zum Element. Die Farbe für Trennlinien ist bewusst leise und erreicht keine 3:1: Sie trennt oder ist Hintergrund einer Skala, bei der der Wert immer als Wort danebensteht. Rahmen, an denen man ein Bedienelement erkennt, nehmen die Rahmenfarbe.

Punkte der Duftrichtungen haben einen dünnen Ring in der umgebenden Textfarbe, damit sie sich auch auf dunklem Grund und in ausgewählten Chips abheben.

Hell und dunkel richten sich nach dem Gerät (`prefers-color-scheme`), ohne Umschalter. Dafür die `.dark`-Logik der Komponentenbibliothek passend einstellen.

**Duftrichtungen** (für Flächen, Bänder, Punkte und den Duftverlauf, **nie als Textfarbe**, nie ohne Namen in der Nähe):

| Richtung | Farbe |
|---|---|
| zitrisch, frisch | `#D9A400` |
| aquatisch | `#2E86AB` |
| grün, aromatisch | `#4F7942` |
| blumig | `#C2537A` |
| fruchtig | `#D1495B` |
| holzig | `#7A5230` |
| würzig | `#B5541C` |
| süß, Gourmand | `#9C6B98` |
| Amber, orientalisch | `#C07A0E` |

## Schrift

Selbst gehostet als `woff2`, keine Google-Fonts-Einbindung. Beide unter der Open Font License, die Lizenzdateien gehören ins Repo. Vor dem Herunterladen den Nutzer fragen.

- **Bricolage Grotesque** (600): Parfümnamen und Seitentitel
- **Atkinson Hyperlegible Next** (400, 600): alles andere, gut lesbar auf kleinen Bildschirmen

Größen: 14, 16 (Fließtext, auch in Eingaben, sonst zoomt das iPhone), 20, 28 px.

## Layout

Zuerst für 375 px, **ab 1024 px ein eigenes Laptop-Layout**, geprüft bei 1280 px. Raster in 4-px-Schritten. Linksbündig. Tippziele mindestens 44 px. Für Knöpfe, Eingaben und Auswahlfelder setzt `app.css` das zentral, nicht jede Seite einzeln.

**Navigation:** Am Handy eine feste Leiste unten mit drei Zielen, mit Abstand für `safe-area-inset-bottom`. Ab 1024 px eine Leiste oben: links „PerfumeLog“, rechts die drei Ziele und „Abmelden“. Der Inhalt ist dann bis 1152 px breit, keine schmale Spalte in der Mitte. Am Handy bleibt „Abmelden“ unten in der Inventur.

| Seite | Ab 1024 px | Handy |
|---|---|---|
| Was trage ich? | Auswahl links, Vorschläge rechts | untereinander, Anlässe als große Wörter in zwei Spalten |
| Inventur | 4 Spalten, ab 1280 px 5, darüber das Farbregal | 2 Spalten (ab 640 px 3) |
| Parfüm | Fotos links, Angaben rechts | untereinander |
| Anlegen, Ändern | zwei Spalten | eine Spalte |

**Wenige Kästen.** Ordnung entsteht durch Abstand, Schriftgröße und Trennlinien. Einen Rahmen bekommen nur Eingaben und Auswahlknöpfe, die man daran erkennt. Keine Rahmen um Vorschläge, Meldungen, Trefferlisten und leere Ansichten. Meldungen sind eine ruhig gefüllte Fläche, Trefferlisten haben Trennlinien.

## Farbe im Einsatz

- **Hauptrichtung:** Jeder Duft hat eine. Sie ist wählbar, sobald er mehrere Richtungen hat. Ohne Wahl gilt die erste in der Reihenfolge der Tabelle oben. Aus einer Datenquelle ist es deren erste (stärkste) Richtung
- **Farbfläche:** Das Foto liegt mit Rand auf einer Fläche in der Farbe der Hauptrichtung. Ohne Richtung ist die Fläche ruhig (`--muted`). Ohne Foto stehen dort die Anfangsbuchstaben auf einem ruhigen Feld, nie als Text direkt auf der Farbe
- **Farbband:** ein Streifen mit gleich breiten Abschnitten für alle Richtungen eines Dufts, darunter die Namen als kleiner Text
- **Duftverlauf:** Der Balken hat die Farbe der Hauptrichtung und wird von Kopf zu Basis kräftiger (35, 65, 100 Prozent)
- **Farbregal** (Inventur): ein durchgehendes Band ohne Lücken, auch am Handy in einer Zeile. Seine Abschnitte sind so breit wie der Anteil der Richtung an allen vergebenen Richtungen. Darunter eine Legende mit Farbe, Name und Zahl, am Handy zweispaltig. Die Legendeneinträge sind die Filter-Links, mindestens 44 px hoch. Beim Filtern treten die anderen Abschnitte im Band zurück

## Seiten

- **Was trage ich?:** Die Anlässe sind große Wörter, der gewählte ist kräftig mit einem Farbstrich darunter in der Farbe des besten Vorschlags (ohne Vorschlag in Textfarbe). Bester Vorschlag groß auf seiner Farbfläche, die zwei anderen kompakt. Die Rangfolge ist sichtbar
- **Inventur:** Kacheln mit Farbfläche (3:4), darunter Farbband, Name, Marke. Zahlen, Suche, Farbregal und Füllstand-Filter darüber. Die Filter sind Links: ein Tipp filtert, noch ein Tipp hebt den Filter auf
- **Detail:** oben ein Weg zurück, wie auch im Formular. Reihenfolge: Fotos, Name mit Richtungen und Dupe, Duftverlauf mit Notenbildern, Sillage, Haltbarkeit, weitere Angaben, „Bestand“ mit vier Knöpfen für den Füllstand, „Nachlesen“, eingeklappt „Fotos verwalten“ (ohne Fotos offen). Auf den Fotos selbst liegen keine Knöpfe
- **Anlegen:** Weil der Nutzer anfangs viele Parfüms erfasst, muss es schnell gehen: Suchfeld zuerst, nur Name und Marke sind Pflicht, nach dem Speichern „Nächstes hinzufügen“

## Notenbilder

Im Duftverlauf steht bei jeder Note ein kleines rundes Foto (40 px) über oder neben dem Namen, wie bei Fragrantica.

- Nur frei lizenzierte Fotos von Wikimedia Commons (CC0, gemeinfrei, CC BY, CC BY-SA, **kein** NC oder ND), fest im Programm unter `ui/assets/notes/`. Nie Bilder von Fragrantica oder Parfumo, nie von fremden Servern nachladen
- Jedes Bild hat in `ui/assets/notes/credits.json` Titel, Urheber, Lizenz und Quelle. Die Seite `/credits` („Bildnachweis“, verlinkt unter dem Duftverlauf) zeigt das an
- Eine Note findet ihr Bild über eine Namenstabelle in Deutsch und Englisch, ohne Rücksicht auf Groß- und Kleinschreibung und doppelte Leerzeichen. Nur ganze Namen zählen („Rosmarin“ ist keine „Rose“)
- Unbekannte Noten bekommen einen ruhigen Kreis mit dem Anfangsbuchstaben
- Das Bild ist Schmuck (`alt=""`), der Name steht immer als Text daneben

## Sillage und Haltbarkeit: Regler und Zeitstrahl

**Im Formular** vier Schieberegler (`<input type="range">`, 0 bis 5). Die erste Raste ist „noch offen“. Über dem Regler steht das gewählte Wort, bei der Haltbarkeit mit Dauer („lang, 8 bis 12 Stunden“). Unter dem Regler stehen die Enden der Skala. Ohne Skript lässt sich der Regler trotzdem bedienen. **Gefallen** ist ein fünfter Regler („noch offen“, „1 von 5“ bis „5 von 5“).

**Auf der Detailseite** lassen sich die vier Werte für Sillage und Haltbarkeit unter „Werte verstellen“ ändern und speichern, ohne das ganze Formular.

**Auf der Detailseite:**
- **Haltbarkeit als Zeitstrahl** von 0 bis „über 12 Stunden“ mit zwei Zeilen, „angegeben“ und „bei mir“. Markiert ist der Zeitraum der Stufe. Die Abschnitte schließen lückenlos an: 0–2, 2–4, 4–8, 8–12, ab 12 Stunden. Als Text stehen die Wörter aus [datenquellen.md](datenquellen.md): „unter 2“, „2 bis 3“, „4 bis 7“, „8 bis 12“, „über 12 Stunden“
- **Sillage** hat keine Zeit: dieselbe Darstellung mit fünf gleich breiten Stufen von „hautnah“ bis „raumfüllend“
- Beide immer mit Wort, nie nur als Grafik

## Dupe

Ein Parfüm kann als Dupe eines anderen eingetragen werden („Vintage Radio“ ist ein Dupe von „Paragon“). Im Formular zwei freie Felder, „Dupe von: Name“ und „Marke“, mit Vorschlägen aus der eigenen Sammlung (`datalist`). Das Original muss nicht in der Sammlung sein.

- Detailseite: „Dupe von Paragon (Marke)“. Ist das Original in der Sammlung, ist es ein Link
- Detailseite des Originals: „Dupes davon in deiner Sammlung“ mit Links
- Kachel: eine kleine Zeile „Dupe von Paragon“
- Die Suche der Inventur findet den Dupe auch über Name und Marke des Originals

## UI-Bibliothek

**shadcn-templ v2.** Komponenten immer mit `go tool shadcn-templ add <name>` holen (nie von Hand kopieren), danach `go tool shadcn-templ bundle` für das JavaScript. Einrichtung: [architektur.md](architektur.md), Abschnitt 1.

| Aufgabe | Komponente |
|---|---|
| Aktionen | Button |
| Formulare | Field, Input, Textarea, Native Select, Radio Group |
| Mehrfachauswahl (Duftrichtungen, Jahreszeit, Tageszeit, Anlass) | eigener Auswahl-Chip |
| Sillage, Haltbarkeit, Gefallen | eigener Schieberegler |
| Duftrichtungen | Badge |
| Löschen bestätigen | Alert Dialog |
| Filter am Handy | eigene Filter-Chips (Links), kein Sheet nötig |
| Rückmeldung | Toast |
| Leere Ansichten | eigener Baustein mit Knopf zum nächsten Schritt |
| Laden | Spinner, Skeleton |

Selbst gebaut werden nur: Navigation, Duftverlauf, Zeitstrahl, Schieberegler, Farbfläche, Farbband, Farbregal, Parfümkachel, Auswahl-Chip.

Der Auswahl-Chip ist ein natives Kontrollkästchen in einem `label`, bei einer Einfachauswahl (Tag oder Abend auf der Startseite) ein Radioknopf: Die Toggle Group der Bibliothek schickt in einem normalen Formular keine Werte mit. Ausgewählt ist der Chip in Textfarbe gefüllt, wie der Hauptknopf, ohne sichtbares Kästchen. Icons aus dem Icon-Paket der Bibliothek, keine Emojis. Fotos zum Wischen per CSS Scroll-Snap.

## htmx

**Noch nicht eingebaut.** Alle Formulare und Filter laufen ohne htmx. Wenn es dazukommt, dann nur für: Ergebnisse der Duftdaten-Suche, Filtern in der Inventur, Füllstand schnell ändern. „Was trage ich?“ ist ein normales `GET`-Formular, so lässt sich jeder Anlass als Lesezeichen speichern. Formulare funktionieren auch ohne htmx.

## Texte und Zustände

- Deutsch, du-Form, normale Groß- und Kleinschreibung
- Knöpfe mit Verb: „Parfüm speichern“, „Foto hinzufügen“. Nicht „OK“ oder „Absenden“
- Jede Ansicht hat Zustände für leer, lädt und Fehler. Die leere Inventur lädt zum ersten Eintrag ein
- Fehler sagen, was passiert ist und was man tun kann, z. B. „Fragella-Kontingent ist leer. Such bei Scento oder trag das Parfüm selbst ein.“
- Beschriftungen stehen sichtbar über dem Feld, Platzhalter ersetzen sie nicht

## Nicht

Farbverläufe, Glas-Effekte, Leuchten, Deko-Animationen, überall dieselbe Karte mit Schatten, Großbuchstaben-Labels, Emojis. Bewegung nur als Antwort auf eine Aktion (150 bis 200 ms), mit `prefers-reduced-motion` abschaltbar.
