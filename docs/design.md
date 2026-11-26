# Design

## Idee

Eine ruhige, genaue Oberfläche wie ein gut sortiertes Regal. **Farbe kommt nur von zwei Dingen: den Flakonfotos und den Duftrichtungen.** Deshalb gibt es keine Akzentfarbe. Hauptknöpfe sind in Textfarbe gefüllt.

Das eine Wiedererkennungsmerkmal ist der **Duftverlauf**: Kopf, Herz und Basis untereinander in der Reihenfolge, in der man sie riecht. Ein senkrechter Balken links wird von Schicht zu Schicht kräftiger. Keine gezeichnete Dreiecks-Pyramide, auf 375 px wäre darin kein Platz für Text. Keine erfundenen Zeitangaben.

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

**Duftrichtungen** (nur für Punkte, Streifen und den Duftverlauf, **nie als Textfarbe**, immer mit Namen daneben):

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

Zuerst für 375 px, bis 1280 px benutzbar. Raster in 4-px-Schritten. Linksbündig. Tippziele mindestens 44 px. Für Knöpfe, Eingaben und Auswahlfelder setzt `app.css` das zentral, nicht jede Seite einzeln. Unten eine feste Leiste mit drei Zielen, mit Abstand für `safe-area-inset-bottom`. Am Desktop rückt die Navigation nach oben.

```
 Was trage ich?                    Inventur
 [Uni/Arbeit] [Date] [Ausgehen]    24 Düfte · 3 fast leer
 [Alltag] [Sport] [festlich]       [Suche…]
 [Tag] [Abend]   [Herbst ▾]        [holzig] [süß] [fast leer]
 Richtung: egal ▾
                                   ┌────┐ ┌────┐
 ┌──────────────────────┐          │Foto│ │Foto│
 │      Foto, groß      │          └────┘ └────┘
 │ Name · Marke         │          Name   Name
 │ ▍Kopf  …             │          ▬▬▬    ▬▬  ← Richtungsfarben
 │ █Basis …             │
 │ Passt: Abend, Herbst │
 └──────────────────────┘
 [Foto] Zweiter Treffer
 [Foto] Dritter Treffer
 ─────────────────────────────────
  Was trage ich?   Inventur    +
```

- Bester Vorschlag groß, die zwei anderen kompakt. Die Rangfolge ist sichtbar
- **Inventur:** Parfümkacheln in zwei Spalten (ab 640 px drei): Foto im Format 3:4, darunter Name, Marke und die Duftrichtungen als Punkt mit Name. Ohne Foto steht dort eine ruhige Fläche mit „Kein Foto“. Die Kacheln stehen in der Inventur, darüber Zahlen, Suche und Filter. Die Filter sind Links: ein Tipp filtert, noch ein Tipp hebt den Filter auf. Die Zahl pro Duftrichtung steht im Filter selbst
- **Detail:** oben ein Weg zurück, wie auch im Formular. Das Verwalten der Fotos (hinzufügen, löschen mit Rückfrage) steht eingeklappt unten, ohne Fotos ist es offen. Auf den Fotos selbst liegen keine Knöpfe
- **Detail, Reihenfolge:** Fotos, Name mit Duftrichtungen, Duftverlauf, dann ein Vergleich „angegeben / bei mir“ für Sillage und Haltbarkeit als zwei fünfstufige Balken direkt untereinander, immer mit Wort. Weiter unten „Bestand“ mit Art, Menge und vier Knöpfen für den Füllstand
- **Anlegen:** Weil der Nutzer anfangs viele Parfüms erfasst, muss es schnell gehen: Suchfeld zuerst, Bewertungen als Tipp-Knöpfe, nur Name und Marke sind Pflicht, nach dem Speichern „Nächstes hinzufügen“

## UI-Bibliothek

**shadcn-templ v2.** Komponenten immer mit `go tool shadcn-templ add <name>` holen (nie von Hand kopieren), danach `go tool shadcn-templ bundle` für das JavaScript. Einrichtung: [architektur.md](architektur.md), Abschnitt 1.

| Aufgabe | Komponente |
|---|---|
| Aktionen | Button |
| Formulare | Field, Input, Textarea, Native Select, Radio Group |
| Mehrfachauswahl (Duftrichtungen, Jahreszeit, Tageszeit, Anlass) | eigener Auswahl-Chip |
| Bewertungen | eigener Auswahl-Chip, Einfachauswahl |
| Duftrichtungen | Badge |
| Löschen bestätigen | Alert Dialog |
| Filter am Handy | eigene Filter-Chips (Links), kein Sheet nötig |
| Rückmeldung | Toast |
| Leere Ansichten | eigener Baustein mit Knopf zum nächsten Schritt |
| Laden | Spinner, Skeleton |

Selbst gebaut werden nur: untere Navigation, Duftverlauf, Vergleichsbalken, Parfümkachel, Auswahl-Chip.

Der Auswahl-Chip ist ein natives Kontrollkästchen in einem `label`, bei den Bewertungen ein Radioknopf mit „noch offen“ als erster Wahl: Die Toggle Group der Bibliothek schickt in einem normalen Formular keine Werte mit. Ausgewählt ist der Chip in Textfarbe gefüllt, wie der Hauptknopf, ohne sichtbares Kästchen. Icons aus dem Icon-Paket der Bibliothek, keine Emojis. Fotos zum Wischen per CSS Scroll-Snap.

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
