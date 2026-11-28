# Design

## Idee

Farbig, ruhig, genau, wie Flakons aus farbigem Glas in einem Regal. **Farbe kommt von den Flakonfotos, den Duftrichtungen und nur im Kaufcheck zusätzlich von der direkten Einschätzung.** Deshalb gibt es sonst keine Akzentfarbe. Hauptknöpfe sind in Textfarbe gefüllt. Farbe sitzt im Balken unter dem Foto, in den Richtungskreisen, im Farbregal und in der ruhig getönten Kaufcheck-Entscheidung.

> **Stand v3 (27.11.2026):** Feedbackrunde 1 aus den Screenshots des Nutzers umgesetzt nach [Plan](superpowers/plans/2026-11-27-design-v3.md). Weniger Farbe (keine Farbrahmen mehr ums Foto, kein Balken neben den Noten), Richtungskreise in drei Größen statt Pillen, Pyramiden-Symbole je Schicht, Stift- und Info-Symbole, echter Zeitstrahl, Allrounder-Start, Bestand in ml, direkte Nachlesen-Links.

Das eine Wiedererkennungsmerkmal ist der **Duftverlauf**: Kopf, Herz und Basis untereinander in der Reihenfolge, in der man sie riecht. Ein Pyramiden-Symbol links zeigt die jeweilige Schicht. Keine gezeichnete Dreiecks-Pyramide, auf 375 px wäre darin kein Platz für Text. Der Duftverlauf bekommt keine Zeitangaben. Zeiten gibt es nur beim Zeitstrahl der Haltbarkeit, und nur die dokumentierten (siehe unten).

## Farben

Gewählte Richtung: **B „Magazin“ (Editorial)** mit warmen Neutraltönen und offenem Layout ohne Kasten-Optik. Die Werte gehören in die CSS-Variablen, die `shadcn-templ init` anlegt (`--background`, `--foreground`, `--card`, `--primary`, …). Kein zweites Token-System daneben.

| Rolle | Hell | Dunkel |
|---|---|---|
| Hintergrund (`--background`) | `#F4F1EC` | `#1B1916` |
| Fläche (`--card`, `--popover`) | `#FBF9F5` | `#24211D` |
| Gedämpfte Fläche (`--muted`, `--secondary`, `--accent`) | `#E9E4DA` | `#2C2824` |
| Text, auch Hauptknopf (`--foreground`, `--primary`) | `#221F1A` | `#EFEBE4` |
| Nebentext (`--muted-foreground`) | `#5E574C` | `#AFA89C` |
| Rahmen von Eingaben, Fokusring (`--input`, `--ring`) | `#847C70` | `#7A7367` |
| Trennlinien, leere Balkenfelder (`--border`) | `#DCD6CB` | `#36322C` |
| Gefahr (`--destructive`) | `#A8233B` | `#F08A9B` |

Berechnet auf Hintergrund, Fläche und gedämpfter Fläche: Text erreicht mindestens 12,3:1, Nebentext mindestens 5,6:1, Gefahr mindestens 5,5:1 (gefordert je 4,5:1), die Rahmenfarbe mindestens 3,1:1 (gefordert 3,0:1). Text auf dem Hauptknopf nutzt die Flächenfarbe. Der Fokusring ist mindestens 2 px stark und hat 2 px Abstand zum Element. Die Farbe für Trennlinien ist bewusst leise und erreicht keine 3:1: Sie trennt Abschnitte oder ist Hintergrund einer Skala, bei der der Wert immer als Wort danebensteht. Rahmen, an denen man ein Bedienelement erkennt, nehmen die Rahmenfarbe.

Punkte der Duftrichtungen haben einen dünnen Ring in der umgebenden Textfarbe, damit sie sich auch auf dunklem Grund und in ausgewählten Chips abheben.

Hell und dunkel richten sich standardmäßig nach dem Gerät (`prefers-color-scheme`). Unter `/settings` wählt jedes Konto System, Hell oder Dunkel. Das serverseitig gerenderte `data-theme` und ein kleines externes Skript setzen die `.dark`-Logik vor dem Stylesheet; bei „System“ reagiert sie auch auf einen Wechsel am Gerät.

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
| ledrig | `#6E2B2B` |
| rauchig | `#5F6B73` |
| Oud | `#4B3A5C` |
| pudrig, Moschus | `#B8A9B5` |

## Schrift

Selbst gehostet als `woff2`, keine Google-Fonts-Einbindung. Beide unter der Open Font License, die Lizenzdateien gehören ins Repo. Vor dem Herunterladen den Nutzer fragen.

- **Bricolage Grotesque** (600): Parfümnamen und Seitentitel
- **Atkinson Hyperlegible Next** (400, 600): alles andere, gut lesbar auf kleinen Bildschirmen

**Textstufen:**
- **Seitentitel (`h1`):** 44 px, kräftig (`600`), enge Laufweite (`-0.025em`), Zeilenhöhe `1.05`
- **Untertitel** (Marke · Konzentration · Jahr, Bestandszusammenfassung): 17 px, gedämpft
- **Kachel- und Gruppentitel:** 18 bis 20 px, kräftig
- **Notennamen:** 17 px, kräftig (`600`)
- **Fließtext, Werte und Eingaben:** 16 px normal (sonst zoomt das iPhone)
- **Abschnittsüberschriften** (Duftverlauf, Bestand, Grunddaten): Bricolage Grotesque 22 px, normale Schreibweise, Textfarbe. Sie müssen lauter sein als alles darunter
- **Unterlabels** (Kopfnote/Herznote/Basisnote, angegeben/bei mir, Jahreszeit/Tageszeit/Anlass): 12 px, Großbuchstaben, weit gesperrt (`0.1em` bis `0.12em`), gedämpft

## Icon

Ein Flakon mit drei Schichten (zitrisch, blumig, holzig: Kopf, Herz, Basis) auf dunklem Grund, ohne Verlauf. Quelle ist `ui/assets/icons/icon.svg`. Das PNG für den Home-Bildschirm daraus neu bauen: `rsvg-convert -w 180 -h 180 ui/assets/icons/icon.svg -o ui/assets/icons/apple-touch-icon.png`. Das Quadrat ist voll gefüllt, die Ecken rundet iOS selbst.

## Layout

Zuerst für 375 px, **ab 1024 px ein eigenes Laptop-Layout**, geprüft bei 1280 px. Raster in 4-px-Schritten. Linksbündig. Tippziele mindestens 44 px. Für Knöpfe, Eingaben und Auswahlfelder setzt `app.css` das zentral, nicht jede Seite einzeln.

**Navigation:** Am Handy eine feste Leiste unten mit fünf Zielen, mit Abstand für `safe-area-inset-bottom`. Ab 1024 px eine Leiste oben: links „PerfumeLog“, rechts die fünf Ziele, „Einstellungen“ und „Abmelden“. Der Inhalt ist dann bis 1152 px breit, keine schmale Spalte in der Mitte. Am Handy bleiben „Einstellungen“ und „Abmelden“ unten in der Inventur.

**Tipp-Rückmeldung:** Jeder Link, Knopf, Chip und jede Kachel wird beim Drücken sofort gedimmt (`:active`, ohne Übergang). Dauert ein Seitenwechsel länger als 100 ms, erscheint oben ein 3 px schmaler Ladebalken und das angetippte Element trägt `aria-busy`; Screenreader hören „Seite wird geladen …“. Ab 300 ms legt sich ein ruhiges Skeleton über den Inhalt, damit keine leere Seite entsteht. Es passt zur Zielseite: Startseite, Inventur, Detail, Formular, Layering, Suche und Anmeldung haben eigene Formen. Kein Ladebalken bei Sprungmarken, neuen Tabs, Zusatztasten, Downloads, fremden Adressen oder ungültigen Formularen. Beim Zurückgehen wird alles zurückgesetzt. Die Bewegung entfällt bei `prefers-reduced-motion`; Balken und Skeleton bleiben dann statisch.

| Seite | Ab 1024 px | Handy |
|---|---|---|
| Was trage ich? | Auswahl links, Vorschläge rechts | Top-Vorschläge oben als wischbare Slides (je ein Duft sichtbar), Tag/Abend unter der Überschrift, Anlass-Leiste fest über der Navigation |
| Inventur | 4 Spalten, ab 1280 px 5, darüber das Farbregal | 2 Spalten (ab 640 px 3) |
| Parfüm | Fotos links, Angaben rechts | untereinander |
| Anlegen, Ändern | zwei Spalten | eine Spalte |
| Duftdaten suchen | Treffer in 3 Spalten | eine Spalte |
| Kaufcheck | Entscheidung und ähnliche Düfte links, Duftdaten rechts | untereinander |

**Wenige Kästen (Magazin-Layout).** Ordnung entsteht durch Abstand, klare Textstufen und durchgehende feine Trennlinien (`border-t`) über den Abschnitten. Einen Rahmen bekommen nur Eingaben und Auswahlknöpfe, die man daran erkennt. Keine Rahmen oder Karten um Vorschläge, Abschnitte, Meldungen, Trefferlisten und leere Ansichten. Auch die untere Navigationsleiste am Handy nutzt den warmen Seitengrund. Meldungen sind eine ruhig gefüllte Fläche, Trefferlisten haben Trennlinien.

## Formen

- **Drei Stufen (passend zu Richtung B „Magazin“):** große Flächen, Dialoge und Fotos 8 px, Knöpfe, Eingaben, Chips und Füllstand 6 px, kleine Teile (Farbbalken, Vorschaubilder, Farbregal) 4 px. Innen ist nie runder als außen
- **Keine Pillenform:** `rounded-full` bleibt nur bei echten Kreisen (Notenfoto, Richtungskreis, Punkte auf dem Zeitstrahl, Gefallen-Punkte, Radioknopf). Keine Pillen bei Badges oder Chips
- **Squircle-Zugabe:** Für Browser mit Unterstützung `@supports (corner-shape: squircle) { … corner-shape: squircle; }`

## Farbe im Einsatz

- **Hauptrichtung:** Jeder Duft hat eine. Sie ist wählbar, sobald er mehrere Richtungen hat. Ohne Wahl gilt die erste in der Reihenfolge der Tabelle oben. Aus einer Datenquelle ist es deren erste (stärkste) Richtung
- **Fotofläche:** Bilder aus einer Datenquelle liegen auf weißem Grund mit 4 px Innenabstand und `object-contain`, auch im dunklen Modus. Eigene Fotos liegen auf `--muted`; sie füllen die Fläche (`object-cover`) nur, wenn ihr Seitenverhältnis fast dem Rahmen entspricht, sonst bleiben sie ganz (`object-contain`). In der Detailgalerie stehen eigene Fotos frei ohne Kasten
- **Farbbalken und Farbband:** ein Streifen mit gleich breiten Abschnitten für alle Richtungen eines Dufts direkt unter dem Foto (`colorBar` bei Vorschlägen und unter der Detailgalerie; `colorBand` zusätzlich mit den Namen als kleiner Text in Kacheln)
- **Kaufcheck-Entscheidung:** Eine einzige getönte Fläche nutzt Grün/Aromatisch für „Kauf ist eher sinnvoll“, Amber für Nachkauf oder erst einen vorhandenen Duft testen, Fruchtig für „Kauf ist eher nicht nötig“ und Rauchig für unklar. Dieselbe Farbe erscheint im Symbol und im vollständigen feinen Rahmen. Text bleibt immer in Text- oder Nebentextfarbe; es gibt keine Verläufe und keine weiteren Ergebniskarten
- **Richtungskreise:** Farbiger Kreis und Name daneben, wie bei Parfumo, in drei Größen (groß, mittel, klein), berechnet aus den Noten. Kaufcheck und gemeinsame Richtungen in seinen Vergleichen verwenden dieselben Größen statt einfacher Punkte. Daneben der Hinweis „Größe aus den Noten geschätzt“
- **Pyramiden-Symbol:** je Schicht im Duftverlauf ein eigenes Dreiecks-Symbol
- **Farbregal** (Inventur): ein durchgehendes Band ohne Lücken, auch am Handy in einer Zeile. Seine Abschnitte sind so breit wie der Anteil der Richtung an allen vergebenen Richtungen. Darunter eine Legende mit Farbe, Name und Zahl, am Handy zweispaltig. Die Legendeneinträge sind die Filter-Links, mindestens 44 px hoch. Beim Filtern treten die anderen Abschnitte im Band zurück

## Seiten

- **Was trage ich?:** Startet mit der Vorauswahl „Allrounder“, zeigt sofort Vorschläge. Am Handy stehen die Top-Vorschläge oben als wischbare, quadratische Slides (immer ein Duft sichtbar, per Wischen der nächste), der Duftverlauf steckt je Vorschlag in einem eingeklappten „Duftverlauf zeigen“. „Tag oder Abend“ sitzt kompakt unter der Überschrift, die Anlass-Leiste fest über der unteren Navigation: horizontal wischbar, Allrounder zuerst, Auswahl deutlich markiert. Ein Tipp lädt sofort neu, ohne „Vorschläge aktualisieren“; „Richtung“ steht unter den Vorschlägen. Die Jahreszeit folgt automatisch dem Datum. Ab 1024 px steht die Auswahl links, rechts der beste Vorschlag groß und die zwei anderen kompakt. Die Rangfolge ist sichtbar
- **Inventur:** Kacheln mit ruhiger Fotofläche (3:4), darunter Farbband, Name, Marke und bei Bedarf ein leiser Hinweis auf Probe/Abfüllung oder „fast leer“. Zahlen, Suche, Farbregal, Füllstand-Filter und Sortier-Links darüber. Die Filter sind Links: ein Tipp filtert, noch ein Tipp hebt den Filter auf
- **Detail:** oben ein Weg zurück, wie auch im Formular. Reihenfolge: Fotos mit Vorschaubildern ab zwei Fotos, Name mit Dupe, Duftrichtungen als Kreise, Duftverlauf mit Notenbildern und Info-Knopf für den Bildnachweis, Sillage und Haltbarkeit mit Zeitstrahl und Stift-Knopf zum Verstellen, „Passt zu“ mit Icons in drei Reihen, „Bestand“ mit Stufen und Rest in ml, „Nachlesen“ mit direkten Links zu Parfumo und Fragrantica, eingeklappt „Fotos verwalten“ (ohne Fotos offen, ab zwei Fotos mit Wahl des Titelbilds). Darunter der Layering-Abschnitt „Getestet“ und „Könnte passen“ mit je höchstens drei Einträgen. Auf den Fotos selbst liegen keine Knöpfe
- **Layering:** zwei Auswahlfelder (zuerst, darüber) als normales GET-Formular. Ab 1280 px steht der Vergleich links, Harmonie und Kombis stehen rechts; ab 1536 px darf die Seite bis 1280 px breit werden. Die beiden Düfte stehen offen nebeneinander, durch eine feine Linie getrennt; Werte und Noten liegen ohne Kästen darunter. Im Urteil bleiben nur Fazit, Kurzfakten und Aktionen sichtbar; die ausführliche Begründung steht in einem eingeklappten `details`. Mit einem Duft erscheinen Partner-Vorschläge mit Gründen, mit zwei Düften Urteil, Vor- und Nachteile, Sprühreihenfolge und „Kombi speichern“. Darunter „Meine Kombis“, beste Bewertung zuerst, ändern und löschen mit Rückfrage. Vorschläge tragen den Hinweis „Zum Ausprobieren, nach Faustregeln.“ Auf der Startseite steht „Als Kombi“ mit höchstens zwei gespeicherten Kombis ab Bewertung 4
- **Kaufcheck:** Eigener Menüpunkt und eigene Seite, getrennt vom Anlegen. Die Ergebnisansicht ist vertikal kompakt: kleinere Abstände, engere Vergleichszeilen und flache Jahreszeiten-Kacheln. Suche zuerst bei Scento, mit freiwilligem vorgesehenem Anlass. Ohne exakten Treffer mit abrufbaren Details erscheint ein ausdrücklich auszulösender Fragella-Rückfall. Nach der Wahl steht „Direkte Einschätzung“ als größte Textstufe auf einer getönten Fläche, mit eindeutigem Kaufhinweis und ausformuliertem Grund. Der Kandidatenname ist kleiner, Detailabschnitte und Vergleichswerte sind ruhiger. Die Noten nutzen denselben Duftverlauf mit Kopf, Herz, Basis, Pyramiden-Symbolen und Notenbildern wie die Detailseite. Jahreszeiten erscheinen mit den dort ebenfalls verwendeten Symbolen und Namen. Die Ähnlichkeitsskala erklärt ihre Schwelle. Bis zu drei verfügbare und drei leere ähnliche eigene Düfte folgen in getrennten offenen Zeilen mit Trennlinien und Links zur Detailseite. Ein exakt gleicher leerer Duft erhält einen Nachkauf-Hinweis und direkten Link. Kandidaten werden nicht gespeichert
- **Duftdaten suchen, Warten:** Dauert eine Suche länger als 100 ms, ersetzen „Suche läuft …“ und Platzhalterzeilen die alten Treffer (einspaltig, am Handy in Form der Trefferliste). Beim Antippen eines Treffers erscheint darin „Wird geladen …“. Ein zweites Absenden während der Suche wird verworfen, damit es kein Fragella-Kontingent kostet (`loading.js`). Die Platzhalter pulsieren nur ohne `prefers-reduced-motion`
- **Anlegen:** Weil der Nutzer anfangs viele Parfüms erfasst, muss es schnell gehen: Suchfeld zuerst, nur Name und Marke sind Pflicht (Marke mit Vorschlägen aus der eigenen Sammlung), optional gleich ein eigenes Foto, nach dem Speichern „Nächstes hinzufügen“
- **Anmelden und Konto einrichten:** Unter dem Passwort steht „Passwort anzeigen“ (natives Kästchen, `show-password.js`). Bei der Login-Sperre nennt die Meldung die Restzeit in Minuten. Die Felder tragen `autocomplete`, damit Passwortmanager sie richtig füllen
- **Einstellungen:** Zwei offene Abschnitte für „Darstellung“ und „Fragella“, ab 1024 px mit Erklärung links und Formular rechts. Die drei Farbmodi sind native Radioknöpfe mit kleiner Hell-/Dunkel-Vorschau. Solange kein Fragella-Schlüssel eingetragen ist, stehen ein Link zum Developer Dashboard, Eingabe und Speichern dort; ab 640 px stehen Eingabe und Knopf nebeneinander. Danach erscheinen nur Status, Hinweis auf die verschlüsselte Speicherung und „Löschen“. Zum Ersetzen wird der Schlüssel zuerst gelöscht. Ein Schlüssel aus der Serverkonfiguration ist hier nur lesbar
- **Formular (Anlegen und Ändern):** vier Blöcke mit Überschrift, „Grunddaten“, „Duftverlauf“ (Noten mit Pyramiden-Symbol, Duftrichtungen), „Wann passt er?“ (Jahreszeit, Tageszeit, Anlass) und „Dein Eindruck“, dazu „Extras“. Selten Gebrauchtes ist eingeklappt (natives `details`): Noten ohne Aufteilung, Hauptrichtung, Herstellerangaben, Dupe, Notiz und Link. Hat ein Bereich schon einen Wert, ist er offen. Verlangt der Browser eine Korrektur in einem zugeklappten Bereich, klappt `open-invalid.js` ihn auf

## Notenbilder

Im Duftverlauf steht bei jeder Note ein kleines rundes Foto (40 px) über oder neben dem Namen, wie bei Fragrantica. Der Kaufcheck nutzt denselben Verlauf mit etwas engeren Abständen.

- Umfang: 200 verbreitete Noten mit deutscher und englischer Alias-Zuordnung. Die Auswahl orientiert sich an den [Häufigkeiten bei Perfumediary](https://perfumediary.com/notes/) und einer [Materialliste der Parfümerie](https://skinandtonics.com/perfume-primer-part-4-common-perfume-notes-ingredients/). Reine Molekülnamen bekommen kein irreführendes Naturfoto
- Nur frei lizenzierte Fotos und botanische Illustrationen von Wikimedia Commons (CC0, gemeinfrei, CC BY, CC BY-SA, **kein** NC oder ND), fest im Programm unter `ui/assets/notes/`. Nie Bilder von Fragrantica oder Parfumo, nie von fremden Servern nachladen
- Jedes Bild hat in `ui/assets/notes/credits.json` Titel, Urheber, Lizenz und Quelle. Die Seite `/credits` („Bildnachweis“) ist über einen Info-Symbol-Knopf neben der Überschrift des Duftverlaufs verlinkt
- Eine Note findet ihr Bild über eine Namenstabelle in Deutsch und Englisch, ohne Rücksicht auf Groß- und Kleinschreibung und doppelte Leerzeichen. Nur ganze Namen zählen („Rosmarin“ ist keine „Rose“)
- Unbekannte Noten bekommen einen ruhigen Kreis mit dem Anfangsbuchstaben
- Das Bild ist Schmuck (`alt=""`), der Name steht immer als Text daneben
- Jede Note im Duftverlauf ist ein Link zu ihrer Parfumo-Duftnote, unbekannte Namen führen zur Wikipedia-Suche. Der Link ist an der dünnen Unterstreichung erkennbar, das Bild gehört mit zum Tippziel. Im großen Vorschlag der Startseite bleiben die Noten ohne Link, weil die ganze Karte schon verlinkt ist

## Sillage und Haltbarkeit: Regler und Zeitstrahl

**Im Formular** vier Schieberegler (`<input type="range">`, 0 bis 5), sichtbar die beiden „bei mir“, die „angegeben“ unter „Herstellerangaben“. Die erste Raste ist „noch offen“. Über dem Regler steht das gewählte Wort, bei der Haltbarkeit mit Dauer („lang, 8 bis 12 Stunden“). Unter dem Regler stehen die Enden der Skala. Ohne Skript lässt sich der Regler trotzdem bedienen. **Gefallen** ist ein fünfter Regler („noch offen“, „1 von 5“ bis „5 von 5“).

**Auf der Detailseite** lassen sich die vier Werte für Sillage und Haltbarkeit über einen Stift-Knopf (`icon.Pencil`) in der Abschnittsüberschrift ändern und speichern, ohne das ganze Formular.

**Auf der Detailseite:**
- **Haltbarkeit als Zeitstrahl:** Durchgehende 2-px-Achse mit Marken von 0 bis „über 12 Stunden“ mit zwei Zeilen, „angegeben“ (umrandet) und „bei mir“ (gefüllt). Markiert ist der Zeitraum der Stufe mit Punkten an den Enden (ab 12 Stunden nach rechts offen). Die Abschnitte schließen lückenlos an: 0–2, 2–4, 4–8, 8–12, ab 12 Stunden. Als Text stehen die Wörter aus [datenquellen.md](datenquellen.md): „unter 2“, „2 bis 3“, „4 bis 7“, „8 bis 12“, „über 12 Stunden“
- **Sillage:** Dieselbe 2-px-Achse mit fünf Haltepunkten von „hautnah“ bis „raumfüllend“, der Wert als großer Punkt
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
| Formulare | Label, Input, Textarea, Native Select |
| Mehrfachauswahl (Duftrichtungen, Jahreszeit, Tageszeit, Anlass) | eigener Auswahl-Chip |
| Sillage, Haltbarkeit, Gefallen | eigener Schieberegler |
| Löschen bestätigen | Alert Dialog |
| Filter und Sortierung | eigene Filter-Links, kein Sheet nötig |
| Rückmeldung | Toast |
| Leere Ansichten | eigener Baustein mit Knopf zum nächsten Schritt |

Selbst gebaut werden nur: Navigation, Duftverlauf, Richtungskreise, Passung („Passt zu“), Zeitstrahl, Schieberegler, Fotofläche, Farbband, Farbregal, Parfümkachel, Auswahl-Chip.

Der Auswahl-Chip ist ein natives Kontrollkästchen in einem `label`, bei einer Einfachauswahl (Tag oder Abend auf der Startseite) ein Radioknopf: Die Toggle Group der Bibliothek schickt in einem normalen Formular keine Werte mit. Ausgewählt ist der Chip in Textfarbe gefüllt, wie der Hauptknopf, ohne sichtbares Kästchen. Im Formular teilen sich die Chips einer Gruppe einen Rahmen mit Trennlinien (Raster ohne Lücken in der letzten Zeile), damit nicht Dutzende einzelne Kästen entstehen. Icons aus dem Icon-Paket der Bibliothek, keine Emojis. Fotos zum Wischen per CSS Scroll-Snap.

## htmx

**Noch nicht eingebaut.** Alle Formulare und Filter laufen ohne htmx. Wenn es dazukommt, dann nur für: Ergebnisse der Duftdaten-Suche, Filtern in der Inventur, Füllstand schnell ändern. „Was trage ich?“ ist ein normales `GET`-Formular, so lässt sich jeder Anlass als Lesezeichen speichern. Formulare funktionieren auch ohne htmx.

## Texte und Zustände

- Deutsch, du-Form, normale Groß- und Kleinschreibung im Fließtext und auf Knöpfen (Großbuchstaben nur für kurze Unterlabels)
- Knöpfe mit Verb: „Parfüm speichern“, „Foto hinzufügen“. Nicht „OK“ oder „Absenden“
- Jede Ansicht hat Zustände für leer, lädt und Fehler. Die leere Inventur lädt zum ersten Eintrag ein
- Fehler sagen, was passiert ist und was man tun kann, z. B. „Fragella-Kontingent ist leer. Such bei Scento oder trag das Parfüm selbst ein.“
- Beschriftungen stehen sichtbar über dem Feld, Platzhalter ersetzen sie nicht

## Nicht

Farbverläufe, Glas-Effekte, Leuchten, Deko-Animationen, überall dieselbe Karte mit Schatten, Emojis. Bewegung nur als Antwort auf eine Aktion (150 bis 200 ms), mit `prefers-reduced-motion` abschaltbar.
