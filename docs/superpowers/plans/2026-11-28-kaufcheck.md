# Kaufcheck als eigener Bereich

Stand 28.11.2026.

## Ziel

Vor einem Kauf soll die App zeigen, ob ein Duft die Sammlung sinnvoll ergänzt oder einem vorhandenen Duft sehr ähnlich ist. Der Kaufcheck bekommt einen eigenen Menüpunkt und die eigene Seite `/purchase`. Er gehört nicht zum Formular „Neues Parfüm“ und speichert keine Kandidaten.

## Ablauf

1. Der Nutzer gibt Marke oder Namen ein und kann den vorgesehenen Anlass wählen.
2. Die erste Suche geht an Scento und kostet kein Fragella-Kontingent.
3. Die Treffer führen zu einer Prüfung mit den abrufbaren Noten, Richtungen, Jahreszeiten und Anlässen.
4. Nur wenn kein Treffer mit abrufbaren Details genau zur Eingabe passt oder Scento ausfällt, bietet die Seite eine bewusst ausgelöste Fragella-Suche an. Sie verbraucht Kontingent und wird nie automatisch gestartet.
5. Das Ergebnis erklärt sein Urteil und verlinkt ähnliche eigene Düfte.

Als exakt gilt ein Treffer, wenn Name, die Verbindung aus Marke und Name oder die Verbindung aus Name und Marke nach dem Zusammenfassen von Leerzeichen und ohne Rücksicht auf Groß- und Kleinschreibung der Eingabe entsprechen. Ein exakter Treffer ohne Detail-Reference erlaubt den Fragella-Rückfall trotzdem, weil sonst keine Duftdaten verglichen werden können. Bei einer unvollständigen Trefferliste bezieht sich der Hinweis nur auf die geladenen Treffer.

## Regeln

Ein nicht leerer Duft mit gleicher Marke und gleichem Namen wird direkt als vorhanden gemeldet. Leere Flaschen, Abfüllungen und Proben zählen nicht als verfügbare Sammlung. Ist genau derselbe Duft leer, lautet das Urteil „Nachkauf kann sich lohnen“. Ist ein leerer Eintrag dem Kandidaten sehr ähnlich, lautet es „Eher einen leeren Duft nachkaufen“. Diese Hinweise nennen und verlinken den alten Eintrag. Sie setzen voraus, dass der Duft dem Nutzer gefallen hat; das wird im Text offen formuliert.

Ein vorgesehener Anlass hat Vorrang vor den Anlässen der Datenquelle. Ist er bei keinem nicht leeren eigenen Parfüm angehakt, lautet das Urteil „Kauf ist eher sinnvoll“. Ohne Auswahl gelten die Anlässe der Datenquelle.

Für die Ähnlichkeit werden deutsche und englische Notennamen über die vorhandene Alias-Tabelle zusammengeführt. Unbekannte Namen werden nur nach Leerzeichen und Groß- und Kleinschreibung vereinheitlicht.

| Merkmal | Gewicht |
|---|---:|
| gemeinsame Noten | 60 |
| Duftrichtungen | 25 |
| Jahreszeiten | 10 |
| Anlässe | 5 |

Der Ähnlichkeitswert ist der gewichtete Jaccard-Anteil, umgerechnet auf 0 bis 100. Nur vorhandene Merkmale gehen in den Nenner. Ein Urteil „Kauf ist eher nicht nötig“ verlangt mindestens zwei gemeinsame Noten, mindestens 40 % Notenüberschneidung und insgesamt 55 Punkte. Darunter lautet die direkte Einschätzung „Kauf ist eher sinnvoll“. Ein hoher Gesamtwert ohne ausreichende Notenüberschneidung bleibt unklar. Ganz ohne vergleichbare Noten bleibt das Urteil ebenfalls unklar, sofern keine Anlass-Lücke oder ein Nachkauf erkannt wurde. Ist eine Anlass-Lücke und gleichzeitig ein sehr ähnliches verfügbares Profil erkennbar, lautet das Urteil „Erst einen vorhandenen Duft dafür testen“.

Die höchstens drei ähnlichsten eigenen Düfte zeigen Wert, gemeinsame Noten, Richtungen und Anlässe. Der Kaufcheck ist eine Regelhilfe; er behauptet nicht, dass gleiche Noten denselben Geruch oder dieselbe Wirkung garantieren.

## Aufbau

- `internal/purchase`: reine Prüfung ohne Datenbank oder HTTP
- `internal/web`: eigene Such- und Prüf-Handler, gemeinsame Nutzung der vorhandenen Datenquellen und Caches
- `ui/pages`: eigene Such-, Treffer- und Ergebnisansicht
- `ui/layouts`: fünfter Menüeintrag „Kaufcheck“
- keine Migration und keine neue Tabelle

## Fertig, wenn

- Alle Urteile, Noten-Aliase, leere Flaschen, Rangfolge und die Grenze auf drei ähnliche Düfte haben Tests.
- Scento wird zuerst aufgerufen. Bei einem exakten Treffer mit Details erscheint kein Fragella-Angebot; ohne solchen Treffer startet nur der Nutzer Fragella.
- Ein Kandidat wird nicht in der Inventur gespeichert.
- Die eigene Seite einschließlich Menü ist bei 375 und 1280 px hell und dunkel geprüft.
- `make check` ist grün.
